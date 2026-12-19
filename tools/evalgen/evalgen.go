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

	"github.com/paulsonkoly/chess-3/tools/evalgen/parsed"
	"github.com/paulsonkoly/chess-3/tools/evalgen/transform"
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

	traceTransform, err := transform.NewTraceTransform(forest)
	if err != nil {
		panic(err)
	}

	transforms := []Transformer{transform.Pragma{}, traceTransform}
	for _, transform := range transforms {
		transform.Transform(forest)
	}

	if err = writeOutput(outputDir, forest); err != nil {
		panic(err)
	}
}

func loadInput(inputDir string) (*parsed.Forest, error) {
	forest := parsed.Forest{FSet: token.NewFileSet(), Trees: make(map[string]*ast.File)}

	if err := loadDir(inputDir, "", &forest); err != nil {
		return nil, err
	}

	return &forest, nil
}

func loadDir(evalPkgPath, subDir string, forest *parsed.Forest) error {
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

		tree, err := parser.ParseFile(forest.FSet, filename, nil, parser.ParseComments)
		if err != nil {
			return fmt.Errorf("input error (%s) %w", filename, err)
		}

		forest.Trees[truncname] = tree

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

func writeOutput(outputDir string, forest *parsed.Forest) error {
	for truncname, tree := range forest.Trees {
		filename := filepath.Join(outputDir, truncname)
		dirname := filepath.Dir(filename)

		stat, err := os.Stat(dirname)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				if err := os.MkdirAll(dirname, os.ModeDir|0o770); err != nil {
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

		err = format.Node(out, forest.FSet, tree)

		if err != nil {
			return fmt.Errorf("output error (%s) %w", filename, err)
		}
	}
	return nil
}

type Transformer interface {
	Transform(forest *parsed.Forest) error
}
