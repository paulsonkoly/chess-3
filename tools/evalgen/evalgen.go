// evalgen is a code transformer that takes the engine eval package
// implementation and rewrites it for the tuner. The main purpose is to provide
// coeff tracing.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"

	"github.com/paulsonkoly/chess-3/tools/evalgen/transform"
	"golang.org/x/tools/go/packages"
)

func main() {
	var (
		inputDir  string
		outputDir string
	)

	flag.StringVar(&inputDir, "inputDir", "../../eval", "input package (eval sources)")
	flag.StringVar(&outputDir, "outputDir", "./eval", "output directory")

	pkg, err := load(inputDir)
	if err != nil {
		panic(err)
	}

	// forest, err := parsed.LoadInput(inputDir)
	// if err != nil {
	// 	panic(err)
	// }
	//
	// if err = forest.TypeCheck(); err != nil {
	// 	panic(err)
	// }
	//
	trace, err := transform.NewTrace(pkg)
	if err != nil {
		panic(err)
	}

	transforms := []Transformer{transform.Pragma{}, trace}
	for _, transform := range transforms {
		transform.Transform(pkg)
	}

	if err = write(inputDir, outputDir, pkg); err != nil {
		panic(err)
	}
}

type Transformer interface {
	Transform(*packages.Package) error
}

func load(inputDir string) (*packages.Package, error) {
	cfg := &packages.Config{
		Mode: packages.NeedName |
			packages.NeedFiles |
			packages.NeedSyntax |
			packages.NeedTypes |
			packages.NeedTypesInfo |
			packages.NeedImports,
		Dir: inputDir,
	}

	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		return nil, fmt.Errorf("loading package (%s) %w", inputDir, err)
	}

	if packages.PrintErrors(pkgs) > 0 {
		return nil, fmt.Errorf("loading package (%s) error", inputDir)
	}


	return pkgs[0], nil
}

func write(inputDir, outputDir string, pkg *packages.Package) error {
	if err := os.RemoveAll(outputDir); err != nil {
		return fmt.Errorf("write error (%s) %w", outputDir, err)
	}

	for i, file := range pkg.Syntax {
		inputname := pkg.GoFiles[i]
		absname, err := filepath.Abs(inputDir)
		if err != nil {
			return fmt.Errorf("write error (%s) %w", inputDir, err)
		}
		relname, err := filepath.Rel(absname, inputname)
		if err != nil {
			return fmt.Errorf("write error (%s, %s) %w", inputDir, inputname, err)
		}

		outputname := filepath.Join(outputDir, relname)
		dirname := filepath.Dir(outputname)

		stat, err := os.Stat(dirname)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				if err := os.MkdirAll(dirname, os.ModeDir|0o770); err != nil {
					return fmt.Errorf("output error (%s) %w", outputDir, err)
				}
			} else {
				return fmt.Errorf("output error (%s) %w", dirname, err)
			}
		} else {
			if !stat.IsDir() {
				return fmt.Errorf("output error (%s) not a dir", dirname)
			}
		}

		var buf bytes.Buffer
		if err := format.Node(&buf, pkg.Fset, file); err != nil {
			return err
		}

		if err := os.WriteFile(outputname, buf.Bytes(), 0644); err != nil {
			return err
		}
	}
	return nil
}
