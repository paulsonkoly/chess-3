// evalgen is a code transformer that takes the engine eval package
// implementation and rewrites it for the tuner. The main purpose is to provide
// coeff tracing.
package main

import (
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	var (
		inputDir  string
		outputDir string
	)

	flag.StringVar(&inputDir, "inputDir", "../../eval", "input package (eval sources)")
	flag.StringVar(&outputDir, "outputDir", "./eval", "output directory")

	forest, err := loadInput(inputDir)
	if err != nil {
		panic(err)
	}

	if err = os.RemoveAll(outputDir); err != nil {
		panic(err)
	}

	if err = writeOutput(outputDir, forest); err != nil {
		panic(err)
	}
}

type Forest struct {
	fset  *token.FileSet
	trees map[string]*ast.File
}

func loadInput(inputDir string) (*Forest, error) {
	forest := Forest{fset: token.NewFileSet(), trees: make(map[string]*ast.File)}

	if err := loadDir(inputDir, "", &forest); err != nil {
		return nil, err
	}

	return &forest, nil
}

func loadDir(evalPkgPath, subDir string, forest *Forest) error {
	dir := filepath.Join(evalPkgPath, subDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("input error (%s) %w", dir, err)
	}

	for _, entry := range entries {
		basename := entry.Name()
		truncname := filepath.Join(subDir, basename)
		filename := filepath.Join(evalPkgPath, truncname)

		if entry.IsDir() {
			if err := loadDir(evalPkgPath, truncname, forest); err != nil {
				return err
			}
			continue
		}

		if filepath.Ext(basename) != ".go" || strings.Contains(basename, "_test.go") {
			continue
		}

		tree, err := parser.ParseFile(forest.fset, filename, nil, parser.ParseComments)
		if err != nil {
			return fmt.Errorf("input error (%s) %w", filename, err)
		}

		forest.trees[truncname] = tree

		fmt.Printf("Package: %s File: %s\n", tree.Name.Name, filename)

		// // Manipulate AST here.
		// ast.Inspect(file, func(n ast.Node) bool {
		// 	if fn, ok := n.(*ast.FuncDecl); ok {
		// 		fmt.Println("Function:", fn.Name.Name)
		// 	}
		// 	return true
		// })

	}
	return nil
}

func writeOutput(outputDir string, forest *Forest) error {
	for truncname, tree := range forest.trees {
		filename := filepath.Join(outputDir, truncname)
		dirname := filepath.Dir(filename)

		stat, err := os.Stat(dirname)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				if err := os.Mkdir(dirname, os.ModeDir|0o770); err != nil {
					return fmt.Errorf("output error *%s) %w", outputDir, err)
				}
			} else {
				return fmt.Errorf("output error (%s) %w", dirname, err)
			}
		} else {
			if !stat.IsDir() {
				return fmt.Errorf("output error (%s) not a dir", dirname)
			}
		}

		out, err := os.Create(filename)
		if err != nil {
			return fmt.Errorf("output error (%s) %w", filename, err)
		}
		defer out.Close()

		err = format.Node(out, forest.fset, tree)

		if err != nil {
			return fmt.Errorf("output error (%s) %w", filename, err)
		}
	}
	return nil
}
