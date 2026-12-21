// evalgen is a code transformer that takes the engine eval package
// implementation and rewrites it for the tuner. The main purpose is to provide
// coeff tracing, so the tuner only calculates gradients for the coefficients
// that are relevant to a position.
package main

import (
	"bytes"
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
	flag.StringVar(&outputDir, "outputDir", "../tuner/eval", "output directory (generated tuner eval package)")

	pkg, err := load(inputDir)
	if err != nil {
		panic(err)
	}

	trace, err := transform.NewTrace(pkg)
	if err != nil {
		panic(err)
	}

	transforms := []Transformer{transform.Pragma{}, trace}
	for _, transform := range transforms {
		if err := transform.Transform(pkg); err != nil {
			panic(err)
		}
	}

	if err = write(inputDir, outputDir, pkg); err != nil {
		panic(err)
	}

	if err = emitSupport(outputDir, trace); err != nil {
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

// write outputs the transformed eval sources, skipping the CoeffSet
// definition (replaced by the emitted alias) and the engine coefficient data.
func write(inputDir, outputDir string, pkg *packages.Package) error {
	if err := os.RemoveAll(outputDir); err != nil {
		return fmt.Errorf("write error (%s) %w", outputDir, err)
	}

	for i, file := range pkg.Syntax {
		inputname := pkg.GoFiles[i]

		basename := filepath.Base(inputname)
		switch basename {
		case "coeff.go", "coeffs.go":
			continue
		}

		if err := os.MkdirAll(outputDir, os.ModeDir|0o770); err != nil {
			return fmt.Errorf("output error (%s) %w", outputDir, err)
		}

		var buf bytes.Buffer
		buf.WriteString(generatedHeader)
		if err := format.Node(&buf, pkg.Fset, file); err != nil {
			return err
		}

		if err := os.WriteFile(filepath.Join(outputDir, basename), buf.Bytes(), 0644); err != nil {
			return err
		}
	}
	return nil
}
