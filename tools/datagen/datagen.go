package main

import (
	"flag"
	"fmt"
	"os"
	"slices"

	"github.com/paulsonkoly/chess-3/tools/datagen/client"
	"github.com/paulsonkoly/chess-3/tools/datagen/config"
	"github.com/paulsonkoly/chess-3/tools/datagen/server"
)

func main() {
	// flags common between client and server
	var (
		help     bool
		logLevel int
		conf     config.Config
	)
	flag.BoolVar(&help, "h", false, "help")
	flag.IntVar(&logLevel, "log", 0, "log level. Lower numbers enable more logs. see https://pkg.go.dev/log/slog#Level")
	flag.IntVar(&conf.MetricsPort, "metricsPort", 9111, "port for prometheus metrics endpoint (0 disables)")
	flag.IntVar(&conf.GrpcPort, "grpcPort", 9001, "port for GRPC")
	flag.StringVar(&conf.MetricsHost, "metricsHost", "0.0.0.0", "host to bind the metrics endpoint to")
	flag.Parse()

	if help {
		fmt.Fprintln(os.Stderr, "datagen [datagen flags...] [client|server] [command flags]")
		flag.Usage()
		os.Exit(0)
	}

	sIx := slices.Index(os.Args, "server")
	cIx := slices.Index(os.Args, "client")

	switch {
	case sIx == -1 && cIx == -1:
		fmt.Fprintln(os.Stderr, "one of the 'server' or 'client' commands need to be specified")
		os.Exit(1)
	case sIx != -1 && cIx != -1:
		fmt.Fprintln(os.Stderr, "'server' and 'client' commands cannot be both specified")
		os.Exit(1)
	case sIx != -1:
		os.Exit(server.Run(&conf, os.Args[sIx+1:]))
	case cIx != -1:
		os.Exit(client.Run(&conf, os.Args[cIx+1:]))
	}
}
