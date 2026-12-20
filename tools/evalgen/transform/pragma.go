package transform

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/packages"
)

type Pragma struct{}

func (p Pragma) Transform(pkg *packages.Package) error {
	for _, file := range pkg.Syntax {
		filename := pkg.Fset.Position(file.Pos()).Filename
		if err := transformFile(file); err != nil {
			return fmt.Errorf("%s: %w", filename, err)
		}
	}
	return nil
}

func transformFile(file *ast.File) error {
	// Collect pragma ranges from the file's comments.
	ranges, err := pragmaRanges(file.Comments)
	if err != nil {
		return err
	}

	// Filter top-level declarations.
	var decls []ast.Decl
	for _, decl := range file.Decls {
		if !inRange(decl.Pos(), ranges) {
			decls = append(decls, decl)
		}
	}
	file.Decls = decls

	// Filter statements in every statement list.
	ast.Inspect(file, func(n ast.Node) bool {
		switch list := n.(type) {
		case *ast.BlockStmt:
			list.List = filterStmts(list.List, ranges)
		case *ast.CaseClause:
			list.Body = filterStmts(list.Body, ranges)
		case *ast.CommClause:
			list.Body = filterStmts(list.Body, ranges)
		}
		return true
	})

	// Remove pragma comments and comments inside removed regions.
	var comments []*ast.CommentGroup

	for _, group := range file.Comments {
		var kept []*ast.Comment

		for _, comment := range group.List {
			if !isTunerPragma(comment) && !inRange(comment.Pos(), ranges) {
				kept = append(kept, comment)
			}
		}

		if len(kept) > 0 {
			group.List = kept
			comments = append(comments, group)
		}
	}

	file.Comments = comments

	return nil
}

type pragmaRange struct {
	start token.Pos
	end   token.Pos
}

func filterStmts(stmts []ast.Stmt, ranges []pragmaRange) []ast.Stmt {
	var kept []ast.Stmt
	for _, stmt := range stmts {
		if !inRange(stmt.Pos(), ranges) {
			kept = append(kept, stmt)
		}
	}
	return kept
}

func pragmaRanges(comments []*ast.CommentGroup) ([]pragmaRange, error) {
	var ranges []pragmaRange
	var off *ast.Comment

	for _, group := range comments {
		for _, comment := range group.List {
			switch strings.TrimSpace(comment.Text) {
			case "// tuner:off":
				if off != nil {
					return nil, fmt.Errorf("nested tuner:off")
				}
				off = comment

			case "// tuner:on":
				if off == nil {
					return nil, fmt.Errorf("tuner:on without tuner:off")
				}

				ranges = append(ranges, pragmaRange{
					start: off.Pos(),
					end:   comment.End(),
				})
				off = nil
			}
		}
	}

	if off != nil {
		return nil, fmt.Errorf("unclosed tuner:off")
	}

	return ranges, nil
}

func inRange(pos token.Pos, ranges []pragmaRange) bool {
	for _, r := range ranges {
		if pos > r.start && pos < r.end {
			return true
		}
	}
	return false
}

func isTunerPragma(comment *ast.Comment) bool {
	switch strings.TrimSpace(comment.Text) {
	case "// tuner:off", "// tuner:on":
		return true
	}
	return false
}
