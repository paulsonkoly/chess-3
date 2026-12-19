package parsed

import (
	"go/ast"
	"go/token"
)

type Forest struct {
	FSet  *token.FileSet
	Trees map[string]*ast.File
}
