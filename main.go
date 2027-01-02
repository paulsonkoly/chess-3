package main

import (
	"flag"
	"os"
	"runtime"
	"runtime/pprof"

	"slices"

	"github.com/paulsonkoly/chess-3/bench"
	"github.com/paulsonkoly/chess-3/uci"
)

var cpuProf = flag.String("cpuProf", "", "cpu profile file name")
var memProf = flag.String("memProf", "", "mem profile file name")

func main() {

	flag.Parse()

	if *cpuProf != "" {
		cpu, err := os.Create(*cpuProf)
		if err != nil {
			panic(err)
		}
		err = pprof.StartCPUProfile(cpu)
		if err != nil {
			panic(err)
		}
		defer pprof.StopCPUProfile()
	}

	switch {

	case slices.Contains(os.Args, "egbench"):
		bench.Run(bench.EGSet[:])

	case slices.Contains(os.Args, "bench"):
		// openbench compatibility bench
		bench.Run(bench.OBSet[:])

	default:
		uci.NewDriver().Run()
	}

	if *memProf != "" {
		f, err := os.Create(*memProf)
		if err != nil {
			panic(err)
		}
		defer f.Close() // error handling omitted for example
		runtime.GC()    // get up-to-date statistics
		if err := pprof.WriteHeapProfile(f); err != nil {
			panic(err)
		}
	}
}
