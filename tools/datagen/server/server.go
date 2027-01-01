package server

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/paulsonkoly/chess-3/tools/datagen/app"
	"github.com/paulsonkoly/chess-3/tools/datagen/config"
	"github.com/paulsonkoly/chess-3/tools/datagen/sampling"
	"github.com/paulsonkoly/chess-3/tools/datagen/shim"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"golang.org/x/sync/errgroup"
)

const (
	positionsQueueDepth = 16
	bucketsQueueDepth   = 16
)

type ServerConfig struct {
	config.Config
	GrpcHost    string
	openingSeed uint64
	epd         string
	positions   int
	slack       int

	shim.GameConfig
}

var serverConfig ServerConfig

func Run(config *config.Config, args []string) int {
	sFlags := flag.NewFlagSet("server", flag.ExitOnError)
	sFlags.StringVar(&serverConfig.GrpcHost, "grpcHost", "0.0.0.0", "grpc address to bind")
	sFlags.StringVar(&serverConfig.epd, "epd", "", "epd file name for the final positions database")
	sFlags.IntVar(&serverConfig.positions, "positions", 0, "stop after this many positions have been written, 0 disables")
	sFlags.IntVar(
		&serverConfig.slack,
		"slack",
		0,
		"accept while a bucket is at most slack above the least filled one, bounds imbalance at slack+1; 0 is strict",
	)
	sFlags.Uint64Var(
		&serverConfig.openingSeed,
		"openingSeed",
		0,
		"random seed used for generating openings. Default 0 is a current time based seed.",
	)

	sFlags.IntVar(&serverConfig.SoftNodes, "softNodes", 15_000, "soft node count for search")
	sFlags.IntVar(&serverConfig.HardNodes, "hardNodes", 8_000_000, "hard node count for search")

	sFlags.BoolVar(&serverConfig.Draw, "draw", true, "enable draw adjudication")
	sFlags.IntVar(&serverConfig.DrawAfter, "drawAfter", 40, "enables draw adjudication after this many moves")
	sFlags.IntVar(
		&serverConfig.DrawMargin,
		"drawMargin",
		50,
		"position considered draw with this margin in adjudication (cp)",
	)
	sFlags.IntVar(&serverConfig.DrawCount, "drawCount", 4, "number of positions drawn back to back for adjudication")

	sFlags.BoolVar(&serverConfig.Win, "win", true, "enable win adjudication")
	sFlags.IntVar(&serverConfig.WinAfter, "winAfter", 40, "enables win adjudication after this many moves")
	sFlags.IntVar(
		&serverConfig.WinMargin,
		"winMargin",
		600,
		"positions considered win with this margin in adjudication (cp)",
	)
	sFlags.IntVar(&serverConfig.WinCount, "winCount", 4, "number of positions won back to back for adjudication")

	sFlags.IntVar(&serverConfig.OpeningDepth, "openingDepth", 8, "number of random generated opening moves")
	sFlags.IntVar(
		&serverConfig.OpeningMargin,
		"openingMargin",
		-1,
		"margin for what's considered to be balanced opening, -1 to disable (cp)",
	)
	sFlags.BoolVar(
		&serverConfig.OpeningAlternate,
		"openingAlternate",
		false,
		"alternate opening depth between openingDepth and openingDepth+1",
	)

	sFlags.BoolVar(
		&serverConfig.FilterNoisy,
		"filterNoisy",
		true,
		"omit noisy positions (captures, promotions) from the output",
	)
	sFlags.BoolVar(&serverConfig.FilterMate, "filterMate", true, "omit positions with a mate score from the output")
	sFlags.BoolVar(
		&serverConfig.FilterInCheck,
		"filterInCheck",
		true,
		"omit positions where the side to move is in check from the output",
	)

	sFlags.IntVar(&serverConfig.SamplePerGame, "samplePerGame", 15, "sample this many positions per game, 0 disables")

	sFlags.BoolVar(
		&serverConfig.TBCorrect,
		"tbCorrect",
		false,
		"correct WDL labels with the syzygy tablebase, clients must be given tbPath",
	)

	sFlags.BoolVar(&serverConfig.SamplePhase, "samplePhase", true, "sample positions for game phase")
	sFlags.BoolVar(&serverConfig.SampleOutcome, "sampleOutcome", true, "sample positions for outcome")
	sFlags.BoolVar(&serverConfig.SampleImbalance, "sampleImbalance", false, "sample positions for material imbalance")

	sFlags.Parse(args)

	if serverConfig.epd == "" {
		panic(fmt.Errorf("no epd file given"))
	}

	if serverConfig.openingSeed == 0 {
		serverConfig.openingSeed = uint64(time.Now().UnixNano())
		slog.Info("opening seed", slog.Uint64("seed", serverConfig.openingSeed))
	}

	if err := serverConfig.validate(); err != nil {
		slog.Error("invalid server configuration", "error", err)
		return app.ExitFailure
	}

	serverConfig.Config = *config

	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ctx, sigCleanup := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer sigCleanup()

	ds := make([]sampling.Discretiser, 0)
	names := make([]string, 0)
	add := func(name string, d sampling.Discretiser) {
		names = append(names, name)
		ds = append(ds, d)
	}

	if serverConfig.SampleImbalance {
		add("imbalance", sampling.Imbalance{})
	}
	if serverConfig.SamplePhase {
		add("phase", sampling.Phase{})
	}
	if serverConfig.SampleOutcome {
		add("outcome", sampling.Outcome{})
	}

	counters := sampling.NewCounters(ds)

	positionsIn := make(chan *shim.Positions, positionsQueueDepth)
	bucketsOut := make(chan *shim.Buckets, bucketsQueueDepth)

	out, err := os.Create(serverConfig.epd)
	if err != nil {
		slog.Error("failed to create epd file", "file", serverConfig.epd, "error", err)
		return app.ExitFailure
	}
	defer func() {
		if err := out.Close(); err != nil {
			slog.Error("failed to close epd file", "file", serverConfig.epd, "error", err)
		}
	}()

	eg := errgroup.Group{}
	shutdown := make(chan struct{})

	eg.Go(func() error {
		defer close(shutdown)
		err := epdWriter(ctx, out, names, counters, serverConfig.positions, serverConfig.slack, positionsIn, bucketsOut)
		// the writer owns the stop conditions: target reached or a write
		// failure stops the rest of the server, not just the writer
		cancel()
		if err != nil && !errors.Is(err, context.Canceled) {
			return fmt.Errorf("epd writer: %w", err)
		}
		return nil
	})

	if config.MetricsPort != 0 {
		metricsLis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", config.MetricsHost, config.MetricsPort))
		if err != nil {
			slog.Error("failed to bind metrics port", "host", config.MetricsHost, "port", config.MetricsPort, "error", err)
			return app.ExitFailure
		}
		metricsSrv := &http.Server{
			Handler:           promhttp.HandlerFor(registry, promhttp.HandlerOpts{}),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       5 * time.Second,
		}

		eg.Go(func() error {
			if err := metricsSrv.Serve(metricsLis); err != nil && !errors.Is(err, http.ErrServerClosed) {
				cancel()
				return fmt.Errorf("metrics serve: %w", err)
			}
			return nil
		})

		eg.Go(func() error {
			<-ctx.Done()

			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()

			if err := metricsSrv.Shutdown(shutdownCtx); err != nil {
				metricsSrv.Close()
				return fmt.Errorf("metrics shutdown: %w", err)
			}
			return nil
		})
	}

	grpcLis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", serverConfig.GrpcHost, config.GrpcPort))
	if err != nil {
		slog.Error("failed to bind grpc port", "host", serverConfig.GrpcHost, "port", config.GrpcPort, "error", err)
		return app.ExitFailure
	}

	srv := shim.NewServer(shim.ServerConfig{
		GameConfig:  serverConfig.GameConfig,
		OpeningSeed: serverConfig.openingSeed,
		Positions:   positionsIn,
		Buckets:     bucketsOut,
	})

	eg.Go(func() error {
		defer cancel()
		if err := srv.Serve(grpcLis); err != nil {
			return fmt.Errorf("grpc serve: %w", err)
		}
		return nil
	})

	eg.Go(func() error {
		<-shutdown
		finished := make(chan struct{})
		go func() {
			srv.GracefulStop()
			close(finished)
		}()

		select {
		case <-time.After(5 * time.Second):
			srv.Stop()
		case <-finished:
		}
		return nil
	})

	if err := eg.Wait(); err != nil {
		slog.Error("server failed", "error", err)
		return app.ExitFailure
	}

	return 0
}

func epdWriter(
	ctx context.Context,
	out io.Writer,
	names []string,
	counters [][]int,
	target int,
	slack int,
	input <-chan *shim.Positions,
	output chan<- *shim.Buckets,
) (err error) {
	outB := bufio.NewWriter(out)
	defer func() {
		if flushErr := outB.Flush(); err == nil {
			err = flushErr
		}
	}()

	bucketsInit(names, counters)

	written := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case batch := <-input:
			positionsReceived.Add(float64(len(batch.Positions)))

			for _, p := range batch.Positions {
				if len(p.Buckets) != len(counters) {
					continue
				}

				for d, b := range p.Buckets {
					if b < 0 || b >= len(counters[d]) {
						goto nextPosition
					}
				}

				for d, b := range p.Buckets {
					bucketReceivedCounter(names[d], b).Inc()
				}

				for d, b := range p.Buckets {
					if counters[d][b] > slices.Min(counters[d])+slack {
						goto nextPosition
					}
				}

				for d, b := range p.Buckets {
					counters[d][b]++
					bucketGauge(names[d], b).Set(float64(counters[d][b]))
				}

				positionsWritten.Inc()

				if _, err := fmt.Fprintf(outB, "%s; %.1f\n", p.FEN, wdlToEPD(p.WDL)); err != nil {
					return err
				}

				written++
				if target > 0 && written >= target {
					break
				}
			nextPosition:
				continue
			}

			select {
			case output <- shim.NewBuckets(counters):
			case <-ctx.Done():
				return nil
			}

			if target > 0 && written >= target {
				slog.Info("positions target reached", slog.Int("written", written))
				return nil
			}
		}
	}
}

func wdlToEPD(wdl shim.WDL) float64 {
	switch wdl {
	case shim.Draw:
		return 0.5
	case shim.WhiteWins:
		return 1.0
	case shim.BlackWins:
		return 0.0
	}
	panic(fmt.Sprintf("unexpected wdl %d", wdl))
}

func (sc *ServerConfig) validate() error {
	if sc.SoftNodes <= 0 {
		return fmt.Errorf("softNodes must be positive, got %d", sc.SoftNodes)
	}

	if sc.HardNodes < sc.SoftNodes {
		return fmt.Errorf("hardNodes %d must be at least softNodes %d", sc.HardNodes, sc.SoftNodes)
	}

	if sc.Draw {
		switch {
		case sc.DrawAfter < 0:
			return fmt.Errorf("drawAfter %d must not be negative", sc.DrawAfter)
		case sc.DrawCount < 1:
			return fmt.Errorf("drawCount %d must be at least 1", sc.DrawCount)
		case sc.DrawMargin < 0:
			return fmt.Errorf("drawMargin %d must not be negative", sc.DrawMargin)
		}
	}

	if sc.Win {
		switch {
		case sc.WinAfter < 0:
			return fmt.Errorf("winAfter %d must not be negative", sc.WinAfter)
		case sc.WinCount < 1:
			return fmt.Errorf("winCount %d must be at least 1", sc.WinCount)
		case sc.WinMargin < 0:
			return fmt.Errorf("winMargin %d must not be negative", sc.WinMargin)
		}
	}

	if sc.OpeningMargin < -1 {
		return fmt.Errorf("openingMargin %d is invalid, only -1 disables it", sc.OpeningMargin)
	}

	if sc.SamplePerGame < 0 {
		return fmt.Errorf("samplePerGame %d must not be negative", sc.SamplePerGame)
	}

	if sc.positions < 0 {
		return fmt.Errorf("positions %d must not be negative", sc.positions)
	}

	if sc.slack < 0 {
		return fmt.Errorf("slack %d must not be negative", sc.slack)
	}

	return nil
}
