package parsed

import (
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"
)

type Forest struct {
	inputDir string
	Pkg     *packages.Package 
	// FSet     *token.FileSet
	// Trees    map[string]*ast.File
	//
	// TypeInfo *types.Info
}

func LoadInput(inputDir string) (*Forest, error) {
	forest := Forest{inputDir: inputDir, FSet: token.NewFileSet(), Trees: make(map[string]*ast.File)}

	if err := forest.loadDir(inputDir, ""); err != nil {
		return nil, err
	}

	return &forest, nil
}

func (f *Forest) loadDir(evalPkgPath, subDir string) error {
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
			if err := f.loadDir(evalPkgPath, truncname); err != nil {
				return err
			}
			continue
		}

		if filepath.Ext(basename) != ".go" || strings.Contains(basename, "_test.go") {
			continue
		}

		tree, err := parser.ParseFile(f.FSet, filename, nil, parser.ParseComments)
		if err != nil {
			return fmt.Errorf("input error (%s) %w", filename, err)
		}

		f.Trees[truncname] = tree
	}
	return nil
}

func (f *Forest) WriteOutput(outputDir string) error {
	if err := os.RemoveAll(outputDir); err != nil {
		panic(err)
	}

	for truncname, tree := range f.Trees {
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

		err = format.Node(out, f.FSet, tree)

		if err != nil {
			return fmt.Errorf("output error (%s) %w", filename, err)
		}
	}
	return nil
}

func (f *Forest) TypeCheck() error {
	cfg := &packages.Config{
		Mode: packages.NeedName |
			packages.NeedFiles |
			packages.NeedSyntax |
			packages.NeedTypes |
			packages.NeedTypesInfo |
			packages.NeedImports,
		Dir: f.inputDir,
	}

	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		return err
	}

	if packages.PrintErrors(pkgs) > 0 {
		return errors.New("package loading failed")
	}

	f.TypeInfo = pkgs[0].TypesInfo

	return nil
}
