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

type Trace struct {
	layout map[string]CoeffField
}

type CoeffField struct {
	Offset int
	Dims   []int
}

func NewTrace(pkg *packages.Package) (Trace, error) {
	for _, file := range pkg.Syntax {
		filename := pkg.Fset.Position(file.Pos()).Filename
		if strings.Contains(filename, coeffDefFile) {
			layout, err := buildCoeffLayout(file)
			if err != nil {
				return Trace{}, err
			}
			return Trace{layout: layout}, nil
		}
	}

	return Trace{}, errors.New("no coeffSet definition")
}

func buildCoeffLayout(file *ast.File) (map[string]CoeffField, error) {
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
		return nil, fmt.Errorf("CoeffSet struct not found")
	}

	layout := make(map[string]CoeffField)
	offset := 0

	for _, field := range coeffSet.Fields.List {
		dims, err := arrayDimensions(field.Type)
		if err != nil {
			return nil, err
		}

		size := 1
		for _, dim := range dims {
			size *= dim
		}

		for _, name := range field.Names {
			layout[name.Name] = CoeffField{
				Offset: offset,
				Dims:   dims,
			}
			offset += size
		}
	}

	return layout, nil
}

func arrayDimensions(expr ast.Expr) ([]int, error) {
	switch t := expr.(type) {
	case *ast.ArrayType:
		if t.Len == nil {
			return nil, fmt.Errorf("slice found where coefficient array expected")
		}

		lit, ok := t.Len.(*ast.BasicLit)
		if !ok || lit.Kind != token.INT {
			return nil, fmt.Errorf("non-constant array dimension")
		}

		dim, err := strconv.Atoi(lit.Value)
		if err != nil {
			return nil, err
		}

		inner, err := arrayDimensions(t.Elt)
		if err != nil {
			return nil, err
		}

		return append([]int{dim}, inner...), nil

	case *ast.Ident:
		if t.Name == "Score" {
			return nil, nil
		}
		return nil, fmt.Errorf("unexpected coefficient element type %s", t.Name)

	default:
		return nil, fmt.Errorf("unsupported coefficient type %T", expr)
	}
}

func (t Trace) Transform(pkg *packages.Package) error {
	for _, file := range pkg.Syntax {

		filename := pkg.Fset.Position(file.Pos()).Filename
		fmt.Println(filename)
		if strings.Contains(filename, coeffDefFile) {
			continue
		}


		var blocks []*ast.BlockStmt

		ast.Inspect(file, func(n ast.Node) bool {
			if block, ok := n.(*ast.BlockStmt); ok {
				blocks = append(blocks, block)
			}
			return true
		})

		for _, block := range blocks {
			if err := t.transformCoeffBlock(block, pkg); err != nil {
				return fmt.Errorf("%s: %w", filename, err)
			}
		}
	}

	return nil
}

func (t Trace) transformCoeffBlock(block *ast.BlockStmt, pkg *packages.Package) error {
	var result []ast.Stmt

	for _, stmt := range block.List {
		result = append(result, stmt)

		assign, ok := stmt.(*ast.AssignStmt)
		if !ok {
			continue
		}

		accesses := t.collectCoeffAccesses(assign, pkg)

		pos := stmt.Pos()
		fmt.Printf("emit touch for %v\n", pkg.Fset.Position(pos))

		for _, access := range accesses {
			index, err := t.flattenIndex(access)
			if err != nil {
				return err
			}

			result = append(result, makeTouch(index))
		}
	}

	block.List = result
	return nil
}

func (t Trace) collectCoeffAccesses(stmt *ast.AssignStmt, pkg *packages.Package) []coeffAccess {
	var accesses []coeffAccess

	ast.Inspect(stmt, func(n ast.Node) bool {
		index, ok := n.(*ast.IndexExpr)
		if !ok {
			return true
		}

		access, ok := t.findCoeffAccess(index, pkg)
		if !ok {
			return true
		}

		accesses = append(accesses, access)

		// The complete indexing chain has been handled.
		return false
	})

	return accesses
}

//
// // Recursively process all nested statement lists.
// func (t TraceTransform) transformNestedBlocks(stmt ast.Stmt) error {
// 	switch s := stmt.(type) {
// 	case *ast.BlockStmt:
// 		return t.transformCoeffBlock(s)
//
// 	case *ast.IfStmt:
// 		if err := t.transformCoeffBlock(s.Body); err != nil {
// 			return err
// 		}
//
// 		if s.Else != nil {
// 			return t.transformNestedBlocks(s.Else)
// 		}
//
// 	case *ast.ForStmt:
// 		return t.transformCoeffBlock(s.Body)
//
// 	case *ast.RangeStmt:
// 		return t.transformCoeffBlock(s.Body)
//
// 	case *ast.SwitchStmt:
// 		return t.transformCaseClauses(s.Body.List)
//
// 	case *ast.TypeSwitchStmt:
// 		return t.transformCaseClauses(s.Body.List)
//
// 	case *ast.SelectStmt:
// 		for _, stmt := range s.Body.List {
// 			clause := stmt.(*ast.CommClause)
//
// 			var err error
// 			clause.Body, err = t.transformStatements(clause.Body)
// 			if err != nil {
// 				return err
// 			}
// 		}
//
// 	case *ast.LabeledStmt:
// 		return t.transformNestedBlocks(s.Stmt)
//
// 	default:
// 		fmt.Printf("unhandled AST type %T\n", stmt)
// 	}
//
// 	return nil
// }

// func (t TraceTransform) transformCaseClauses(stmts []ast.Stmt) error {
// 	for _, stmt := range stmts {
// 		clause := stmt.(*ast.CaseClause)
//
// 		var err error
// 		clause.Body, err = t.transformStatements(clause.Body)
// 		if err != nil {
// 			return err
// 		}
// 	}
//
// 	return nil
// }

type coeffAccess struct {
	field   string
	indices []ast.Expr
}

// func (t TraceTransform) collectCoeffAccesses(stmt ast.Stmt) []coeffAccess {
// 	var accesses []coeffAccess
//
// 	ast.Inspect(stmt, func(n ast.Node) bool {
// 		if n == nil {
// 			return false
// 		}
//
// 		// Nested statement lists are processed independently.
// 		switch n.(type) {
// 		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause, *ast.FuncLit:
// 			return false
// 		}
//
// 		expr, ok := n.(ast.Expr)
// 		if !ok {
// 			return true
// 		}
//
// 		access, ok := findCoeffAccess(expr)
// 		if !ok {
// 			return true
// 		}
//
// 		accesses = append(accesses, access)
//
// 		// Avoid collecting the nested IndexExpr nodes again.
// 		return false
// 	})
//
// 	return accesses
// }

// func (t Trace) dbg(n ast.Node) {
// 	var buf bytes.Buffer
// 	if err := format.Node(&buf, t.forest.FSet, n); err != nil {
// 		panic(err)
// 	}
// 	fmt.Println(buf.String())
// }

func (t Trace) findCoeffAccess(expr ast.Expr, pkg *packages.Package) (coeffAccess, bool) {
	var indices []ast.Expr

	fmt.Println("findCoeffAccess")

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

	fmt.Println("===========")

	ident, ok := selector.X.(*ast.Ident)

	if !ok || !isCoeffSetPointer(ident, pkg) {
		return coeffAccess{}, false
	}

	return coeffAccess{
		field:   selector.Sel.Name,
		indices: indices,
	}, true
}

func isCoeffSetPointer(ident *ast.Ident, pkg *packages.Package) bool {
	info := pkg.TypesInfo
	tv, ok := info.Types[ident]
	if !ok {
		return false
	}

	fmt.Println("ident")

	ptr, ok := tv.Type.(*types.Pointer)
	if !ok {
		return false
	}

	fmt.Println("pointer")

	named, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok {
		return false
	}

	fmt.Printf("named %s\n", named.Obj().Name())

	return named.Obj().Name() == "CoeffSet"
}

func (t Trace) flattenIndex(access coeffAccess) (ast.Expr, error) {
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
		stride := 1
		for j := i + 1; j < len(layout.Dims); j++ {
			stride *= layout.Dims[j]
		}

		term := index

		if stride != 1 {
			term = &ast.BinaryExpr{
				X:  index,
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

func makeTouch(index ast.Expr) ast.Stmt {
	return &ast.ExprStmt{
		X: &ast.CallExpr{
			Fun: &ast.SelectorExpr{
				X:   ast.NewIdent("e"),
				Sel: ast.NewIdent("touch"),
			},
			Args: []ast.Expr{index},
		},
	}
}
