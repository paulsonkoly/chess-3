package transform

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"github.com/paulsonkoly/chess-3/tools/evalgen/parsed"
)

const coeffDefFile = "coeff.go"

type TraceTransform struct {
	layout map[string]CoeffField
}

type CoeffField struct {
	Offset int
	Dims   []int
}

func NewTraceTransform(forest *parsed.Forest) (TraceTransform, error) {
	for filename, file := range forest.Trees {
		if strings.Contains(filename, coeffDefFile) {
			layout, err := buildCoeffLayout(file)
			if err != nil {
				return TraceTransform{}, err
			}
			return TraceTransform{layout: layout}, nil
		}
	}
	return TraceTransform{}, errors.New("no coeffSet definition")
}

func buildCoeffLayout(file *ast.File) (map[string]CoeffField, error) {
	layout := make(map[string]CoeffField)

	var coeffSet *ast.StructType

	ast.Inspect(file, func(n ast.Node) bool {
		decl, ok := n.(*ast.TypeSpec)
		if !ok || decl.Name.Name != "CoeffSet" {
			return true
		}

		if st, ok := decl.Type.(*ast.StructType); ok {
			coeffSet = st
		}

		return false
	})

	if coeffSet == nil {
		return nil, fmt.Errorf("CoeffSet struct not found")
	}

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

func (t TraceTransform) Transform(forest *parsed.Forest) error {
	for filename, file := range forest.Trees {
		if strings.Contains(filename, coeffDefFile) {
			continue
		}

		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}

			if err := t.transformCoeffBlock(fn.Body); err != nil {
				return fmt.Errorf("%s: %w", filename, err)
			}
		}
	}

	return nil
}

func (t TraceTransform) transformCoeffBlock(block *ast.BlockStmt) error {
	var result []ast.Stmt

	for _, stmt := range block.List {
		// Transform nested blocks independently.
		if err := t.transformNestedBlocks(stmt); err != nil {
			return err
		}

		accesses, err := t.collectCoeffAccesses(stmt)
		if err != nil {
			return err
		}

		result = append(result, stmt)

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

func (t TraceTransform) transformNestedBlocks(stmt ast.Stmt) error {
	var blocks []*ast.BlockStmt

	ast.Inspect(stmt, func(n ast.Node) bool {
		if n == nil {
			return false
		}

		if block, ok := n.(*ast.BlockStmt); ok {
			blocks = append(blocks, block)
			return false
		}

		// Don't descend into function literals.
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}

		return true
	})

	for _, block := range blocks {
		fmt.Println("nested")
		if err := t.transformCoeffBlock(block); err != nil {
			return err
		}
	}

	return nil
}

type coeffAccess struct {
	field   string
	indices []ast.Expr
}

func (t TraceTransform) collectCoeffAccesses(stmt ast.Stmt) ([]coeffAccess, error) {
	var accesses []coeffAccess
	var resultErr error

	ast.Inspect(stmt, func(n ast.Node) bool {
		if n == nil || resultErr != nil {
			return false
		}

		// Nested blocks are handled separately.
		if _, ok := n.(*ast.BlockStmt); ok {
			return false
		}

		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}

		switch n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt,
			*ast.SwitchStmt, *ast.TypeSwitchStmt,
			*ast.SelectStmt, *ast.ReturnStmt:
			resultErr = fmt.Errorf(
				"coefficient access in control-flow or return statement requires special handling",
			)
			return false
		}

		expr, ok := n.(ast.Expr)
		if !ok {
			return true
		}

		access, ok := findCoeffAccess(expr)
		if !ok {
			return true
		}

		if _, err := t.flattenIndex(access); err != nil {
			resultErr = err
			return false
		}

		accesses = append(accesses, access)

		// We've found the outermost indexed access.
		// Don't collect its nested IndexExpr nodes again.
		return false
	})

	return accesses, resultErr
}

func findCoeffAccess(expr ast.Expr) (coeffAccess, bool) {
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
	if !ok || ident.Name != "coeffs" {
		return coeffAccess{}, false
	}

	return coeffAccess{
		field:   selector.Sel.Name,
		indices: indices,
	}, true
}

func (t TraceTransform) flattenIndex(access coeffAccess) (ast.Expr, error) {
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
		return append([]int{dim}, inner...), err

	case *ast.Ident:
		if t.Name == "Score" {
			return nil, nil
		}
		return nil, fmt.Errorf("unexpected coefficient element type %s", t.Name)

	default:
		return nil, fmt.Errorf("unsupported coefficient type %T", expr)
	}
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
