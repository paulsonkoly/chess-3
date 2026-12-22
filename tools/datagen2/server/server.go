package server

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/paulsonkoly/chess-3/tools/datagen2/app"
	"github.com/paulsonkoly/chess-3/tools/datagen2/config"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"golang.org/x/sync/errgroup"
)

type ServerConfig struct {
	config.Config
	openingSeed int
}

var serverConfig ServerConfig

func Run(config *config.Config, args []string) int {
	sFlags := flag.NewFlagSet("server", flag.ExitOnError)
	sFlags.IntVar(
		&serverConfig.openingSeed,
		"opening seed",
		0,
		"random seed used for generating openings. Default 0 is a current time based seed.",
	)
	sFlags.IntVar(
		&serverConfig.openingSeed,
		"opening seed",
		0,
		"random seed used for generating openings. Default 0 is a current time based seed.",
	)

	sFlags.Parse(args)

	serverConfig.Config = *config

	if serverConfig.openingSeed == 0 {
		serverConfig.openingSeed = time.Now().Nanosecond() ^ int(time.Now().UnixMicro())
		slog.Info("opening seed", slog.Int("seed", serverConfig.openingSeed))
	}

	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ctx, sigCleanup := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer sigCleanup()

	eg := errgroup.Group{}
	shutdown := make(chan struct{})

	eg.Go(func() error {
		defer close(shutdown)
		err := epdWriter(ctx)
		if err != nil && !errors.Is(err, context.Canceled) {
			return fmt.Errorf("epd writer: %w", err)
		}
		return nil
	})

	// srv := shim.NewServer(epdFileName, jobQueue, resultQueue, shutdown)
	// eg.Go(func() error {
	// 	defer cancel()
	// 	defer tunerReady.Set(0)
	// 	if err := srv.Serve(lis); err != nil {
	// 		return fmt.Errorf("grpc serve: %w", err)
	// 	}
	// 	return nil
	// })
	//

	// eg.Go(func() error {
	// 	<-shutdown
	// 	finished := make(chan struct{})
	// 	go func() {
	// 		srv.GracefulStop()
	// 		close(finished)
	// 	}()
	//
	// 	select {
	// 	case <-time.After(5 * time.Second):
	// 		srv.Stop()
	// 	case <-finished:
	// 	}
	// 	return nil
	// })
	//
	if err := eg.Wait(); err != nil {
		slog.Error("server failed", "error", err)
		return app.ExitFailure
	}

	if config.MetricsPort != 0 {
		metricsLis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", config.Host, config.MetricsPort))
		if err != nil {
			slog.Error("failed to bind metrics port", "host", config.Host, "port", config.MetricsPort, "error", err)
			return app.ExitFailure
		}
		metricsSrv := &http.Server{
			Handler:           promhttp.Handler(),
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

	return 0
}

func epdWriter(ctx context.Context) error {
	for {
		time.Sleep(1 * time.Second)
	}
}
