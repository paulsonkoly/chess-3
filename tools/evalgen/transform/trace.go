package transform

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

const coeffDefFile = "coeff.go"

// Trace inserts e.touch(<global coeff id>) calls after every coefficient read
// in the eval package, so the tuner can calculate gradients only for the
// coefficients that are relevant to a position.
type Trace struct {
	layout    map[string]CoeffField
	order     []string
	numCoeffs int
}

type CoeffField struct {
	Offset int
	Dims   []int
	Lanes  int
}

func NewTrace(pkg *packages.Package) (Trace, error) {
	for _, file := range pkg.Syntax {
		filename := pkg.Fset.Position(file.Pos()).Filename
		if strings.Contains(filename, coeffDefFile) {
			layout, order, numCoeffs, err := buildCoeffLayout(file)
			if err != nil {
				return Trace{}, err
			}
			return Trace{layout: layout, order: order, numCoeffs: numCoeffs}, nil
		}
	}

	return Trace{}, errors.New("no coeffSet definition")
}

// Order returns the coefficient field names in CoeffSet declaration order.
func (t Trace) Order() []string { return t.order }

// Layout returns the layout of a coefficient field.
func (t Trace) Layout(field string) (CoeffField, bool) {
	l, ok := t.layout[field]
	return l, ok
}

// NumCoeffs returns the total number of coefficients in CoeffSet.
func (t Trace) NumCoeffs() int { return t.numCoeffs }

func buildCoeffLayout(file *ast.File) (map[string]CoeffField, []string, int, error) {
	var coeffSet *ast.StructType

	ast.Inspect(file, func(n ast.Node) bool {
		decl, ok := n.(*ast.TypeSpec)
		if !ok || decl.Name.Name != "CoeffSet" {
			return true
		}

		coeffSet, _ = decl.Type.(*ast.StructType)
		return false
	})

	if coeffSet == nil {
		return nil, nil, 0, fmt.Errorf("CoeffSet struct not found")
	}

	layout := make(map[string]CoeffField)
	var order []string
	offset := 0

	for _, field := range coeffSet.Fields.List {
		dims, lanes, err := arrayDimensions(field.Type)
		if err != nil {
			return nil, nil, 0, err
		}

		size := lanes
		for _, dim := range dims {
			size *= dim
		}

		for _, name := range field.Names {
			layout[name.Name] = CoeffField{
				Offset: offset,
				Dims:   dims,
				Lanes:  lanes,
			}
			order = append(order, name.Name)
			offset += size
		}
	}

	return layout, order, offset, nil
}

func arrayDimensions(expr ast.Expr) ([]int, int, error) {
	switch t := expr.(type) {
	case *ast.ArrayType:
		if t.Len == nil {
			return nil, 0, fmt.Errorf("slice found where coefficient array expected")
		}

		lit, ok := t.Len.(*ast.BasicLit)
		if !ok || lit.Kind != token.INT {
			return nil, 0, fmt.Errorf("non-constant array dimension")
		}

		dim, err := strconv.Atoi(lit.Value)
		if err != nil {
			return nil, 0, err
		}

		inner, lanes, err := arrayDimensions(t.Elt)
		if err != nil {
			return nil, 0, err
		}

		return append([]int{dim}, inner...), lanes, nil

	case *ast.Ident:
		switch t.Name {
		case "Score":
			return nil, 1, nil
		case "ScorePair":
			return nil, 2, nil
		default:
			return nil, 0, fmt.Errorf("unexpected coefficient element type %s", t.Name)
		}

	default:
		return nil, 0, fmt.Errorf("unsupported coefficient type %T", expr)
	}
}

func (t Trace) Transform(pkg *packages.Package) error {
	if err := t.injectEvalFields(pkg); err != nil {
		return err
	}

	for _, file := range pkg.Syntax {
		filename := pkg.Fset.Position(file.Pos()).Filename
		if strings.Contains(filename, coeffDefFile) {
			continue
		}

		var err error
		ast.Inspect(file, func(n ast.Node) bool {
			if fn, ok := n.(*ast.FuncDecl); ok {
				err = t.transformFunc(fn, pkg)
				return false
			}
			return true
		})
		if err != nil {
			return fmt.Errorf("%s: %w", filename, err)
		}
	}

	return nil
}

// transformFunc inserts touch calls in every statement list of fn. The touch
// calls are emitted on the receiver of fn.
func (t Trace) transformFunc(fn *ast.FuncDecl, pkg *packages.Package) error {
	recv := "e"
	if fn.Recv != nil && len(fn.Recv.List) > 0 && len(fn.Recv.List[0].Names) > 0 {
		recv = fn.Recv.List[0].Names[0].Name
	}

	var err error
	ast.Inspect(fn, func(n ast.Node) bool {
		if err != nil {
			return false
		}

		switch list := n.(type) {
		case *ast.BlockStmt:
			err = t.transformStmtList(&list.List, recv, pkg)
		case *ast.CaseClause:
			err = t.transformStmtList(&list.Body, recv, pkg)
		case *ast.CommClause:
			err = t.transformStmtList(&list.Body, recv, pkg)
		default:
			return true
		}
		return true
	})
	return err
}

func (t Trace) transformStmtList(list *[]ast.Stmt, recv string, pkg *packages.Package) error {
	var result []ast.Stmt

	for _, stmt := range *list {
		result = append(result, stmt)

		assign, ok := stmt.(*ast.AssignStmt)
		if !ok {
			continue
		}

		accesses := t.collectCoeffAccesses(assign, pkg)

		for _, access := range accesses {
			index, err := t.flattenIndex(access, pkg.TypesInfo)
			if err != nil {
				return err
			}

			lanes := t.layout[access.field].Lanes
			for lane := range lanes {
				laneIndex := index
				if lane > 0 {
					laneIndex = &ast.BinaryExpr{
						X:  laneIndex,
						Op: token.ADD,
						Y: &ast.BasicLit{
							Kind:  token.INT,
							Value: strconv.Itoa(lane),
						},
					}
				}
				result = append(result, makeTouch(recv, laneIndex))
			}
		}
	}

	*list = result
	return nil
}

func (t Trace) collectCoeffAccesses(stmt *ast.AssignStmt, pkg *packages.Package) []coeffAccess {
	var accesses []coeffAccess

	ast.Inspect(stmt, func(n ast.Node) bool {
		switch expr := n.(type) {
		case *ast.IndexExpr:
			access, ok := t.findCoeffAccess(expr, pkg)
			if !ok {
				return true
			}

			accesses = append(accesses, access)

			// The complete indexing chain has been handled.
			return false

		case *ast.SelectorExpr:
			// Scalar coefficient fields are read without indexing. Array
			// fields read without a full index chain (eg. len(c.BishopPair))
			// don't access a coefficient value, so they are skipped by the
			// dims check.
			access, ok := t.findScalarCoeffAccess(expr, pkg)
			if !ok {
				return true
			}

			accesses = append(accesses, access)
			return false
		}

		return true
	})

	return accesses
}

type coeffAccess struct {
	field   string
	indices []ast.Expr
}

func (t Trace) findCoeffAccess(expr ast.Expr, pkg *packages.Package) (coeffAccess, bool) {
	var indices []ast.Expr

	for {
		index, ok := expr.(*ast.IndexExpr)
		if !ok {
			break
		}

		indices = append([]ast.Expr{index.Index}, indices...)
		expr = index.X
	}

	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return coeffAccess{}, false
	}

	ident, ok := selector.X.(*ast.Ident)

	if !ok || !isCoeffSetPointer(ident, pkg) {
		return coeffAccess{}, false
	}

	return coeffAccess{
		field:   selector.Sel.Name,
		indices: indices,
	}, true
}

func (t Trace) findScalarCoeffAccess(expr *ast.SelectorExpr, pkg *packages.Package) (coeffAccess, bool) {
	ident, ok := expr.X.(*ast.Ident)
	if !ok || !isCoeffSetPointer(ident, pkg) {
		return coeffAccess{}, false
	}

	field, ok := t.layout[expr.Sel.Name]
	if !ok || len(field.Dims) != 0 {
		return coeffAccess{}, false
	}

	return coeffAccess{field: expr.Sel.Name}, true
}

func isCoeffSetPointer(ident *ast.Ident, pkg *packages.Package) bool {
	info := pkg.TypesInfo
	tv, ok := info.Types[ident]
	if !ok {
		return false
	}

	ptr, ok := tv.Type.(*types.Pointer)
	if !ok {
		return false
	}

	named, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok {
		return false
	}

	return named.Obj().Name() == "CoeffSet"
}

// flattenIndex converts a coefficient access into the flattened global
// coefficient id.
func (t Trace) flattenIndex(access coeffAccess, info *types.Info) (ast.Expr, error) {
	layout, ok := t.layout[access.field]
	if !ok {
		return nil, fmt.Errorf("unknown coefficient field %q", access.field)
	}

	if len(access.indices) != len(layout.Dims) {
		return nil, fmt.Errorf(
			"field %s: expected %d indices, got %d",
			access.field, len(layout.Dims), len(access.indices),
		)
	}

	result := ast.Expr(&ast.BasicLit{
		Kind:  token.INT,
		Value: strconv.Itoa(layout.Offset),
	})

	for i, index := range access.indices {
		stride := layout.Lanes
		for j := i + 1; j < len(layout.Dims); j++ {
			stride *= layout.Dims[j]
		}

		term := asIntExpr(index, info)

		if stride != 1 {
			term = &ast.BinaryExpr{
				X:  term,
				Op: token.MUL,
				Y: &ast.BasicLit{
					Kind:  token.INT,
					Value: strconv.Itoa(stride),
				},
			}
		}

		result = &ast.BinaryExpr{
			X:  result,
			Op: token.ADD,
			Y:  term,
		}
	}

	return result, nil
}

// asIntExpr converts index to an int typed expression if it is not one already.
func asIntExpr(index ast.Expr, info *types.Info) ast.Expr {
	if tv, ok := info.Types[index]; ok && tv.Type != nil {
		if basic, ok := tv.Type.Underlying().(*types.Basic); ok {
			switch basic.Kind() {
			case types.Int, types.UntypedInt:
				return index
			}
		}
	}

	return &ast.CallExpr{
		Fun:  ast.NewIdent("int"),
		Args: []ast.Expr{index},
	}
}

func makeTouch(recv string, index ast.Expr) ast.Stmt {
	return &ast.ExprStmt{
		X: &ast.CallExpr{
			Fun: &ast.SelectorExpr{
				X:   ast.NewIdent(recv),
				Sel: ast.NewIdent("touch"),
			},
			Args: []ast.Expr{index},
		},
	}
}

func (t Trace) injectEvalFields(pkg *packages.Package) error {
	for _, file := range pkg.Syntax {
		var evalSpec *ast.TypeSpec

		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if !ok || spec.Name.Name != "Eval" {
				return true
			}

			evalSpec = spec
			return false
		})

		if evalSpec == nil {
			continue
		}

		st, ok := evalSpec.Type.(*ast.StructType)
		if !ok {
			return fmt.Errorf("Eval is not a struct type")
		}

		for _, field := range st.Fields.List {
			for _, name := range field.Names {
				if name.Name == "trace" {
					// Fields are already injected.
					return nil
				}
			}
		}

		st.Fields.List = append(st.Fields.List,
			&ast.Field{
				Names: []*ast.Ident{ast.NewIdent("seen")},
				Type: &ast.ArrayType{
					Len: ast.NewIdent("NumCoeffs"),
					Elt: ast.NewIdent("uint32"),
				},
			},
			&ast.Field{
				Names: []*ast.Ident{ast.NewIdent("gen")},
				Type:  ast.NewIdent("uint32"),
			},
			&ast.Field{
				Names: []*ast.Ident{ast.NewIdent("trace")},
				Type: &ast.StarExpr{
					X: ast.NewIdent("Trace"),
				},
			},
		)

		return nil
	}

	return fmt.Errorf("Eval struct not found")
}
