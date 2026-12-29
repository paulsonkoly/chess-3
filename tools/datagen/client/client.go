package client

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/tools/datagen/app"
	"github.com/paulsonkoly/chess-3/tools/datagen/config"
	"github.com/paulsonkoly/chess-3/tools/datagen/sampling"
	"github.com/paulsonkoly/chess-3/tools/datagen/shim"
	"github.com/paulsonkoly/chess-3/transp"
)

const (
	// BatchMaxPositions controls the maximal number of positions batched together to send to the server.
	BatchMaxPositions = 200
	// BatchCollectDurationMs is the maximal duration of batch collection in milliseconds.
	BatchCollectDurationMs = 300
	// PositionQueueDepth is the queue depth of the channel between game generators and batch collector.
	PositionQueueDepth = 1000
)

type ClientConfig struct {
	GrpcHost    string
	Threads     int
	TBPath      string
	OpeningBook string

	shim.GameConfig
}

var clientConfig ClientConfig

func Run(config *config.Config, args []string) int {
	cFlags := flag.NewFlagSet("client", flag.ExitOnError)
	cFlags.StringVar(&clientConfig.GrpcHost, "grpcHost", "", "grpc host to dial")
	cFlags.IntVar(
		&clientConfig.Threads,
		"threads",
		0,
		"number of working threads, 0 is num cpus")

	cFlags.StringVar(&clientConfig.TBPath, "tbPath", "", "path to the syzygy tablebase directory for WDL correction, empty to disable")
	cFlags.StringVar(&clientConfig.OpeningBook, "openingBook", "", "path to an epd opening book of endgame positions, empty disables; every thread starts every game from a book position")

	cFlags.Parse(args)

	if clientConfig.Threads == 0 {
		clientConfig.Threads = runtime.NumCPU()
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client, err := shim.NewClient(clientConfig.GrpcHost, config.GrpcPort)
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			panic(err)
		}
	}()

	gameConfig, err := client.GetConfig(ctx)
	if err != nil {
		panic(err)
	}
	clientConfig.GameConfig = gameConfig

	if clientConfig.TBCorrect && clientConfig.TBPath == "" {
		panic(fmt.Errorf("server wants tablebase correction but the client was not given a tbPath"))
	}

	if clientConfig.TBPath != "" && !clientConfig.TBCorrect {
		slog.Warn("tbPath given but the server did not ask for tablebase correction, ignoring it")
	}

	var book *Book
	if clientConfig.OpeningBook != "" {
		book, err = LoadBook(clientConfig.OpeningBook)
		if err != nil {
			panic(fmt.Errorf("opening book: %w", err))
		}
	}

	ds := make([]sampling.Discretiser, 0)

	if clientConfig.SampleImbalance {
		ds = append(ds, sampling.Imbalance{})
	}
	if clientConfig.SamplePhase {
		ds = append(ds, sampling.Phase{})
	}
	if clientConfig.SampleOutcome {
		ds = append(ds, sampling.Outcome{})
	}

	combined := sampling.NewCombined(ds...)
	buckets = Buckets{counters: make([]int, combined.Dim())}

	if config.MetricsPort != 0 {
		metricsLis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", config.MetricsHost, config.MetricsPort))
		if err != nil {
			panic(err)
		}

		go func() {
			if err := http.Serve(metricsLis, promhttp.HandlerFor(registry, promhttp.HandlerOpts{})); err != nil && !errors.Is(err, net.ErrClosed) {
				slog.Error("client metrics serve failed", "error", err)
			}
		}()

		go func() {
			<-ctx.Done()
			metricsLis.Close()
		}()
	}

	wg := sync.WaitGroup{}

	positions := make(chan shim.Position, PositionQueueDepth)

	failed := false

	wg.Go(func() {
		if err := generators(ctx, client, combined, book, positions); err != nil {
			slog.Error("generator failed", "error", err)
			stop()
			failed = true
		}
	})

	wg.Go(func() {
		if err := batchCollector(ctx, client, positions); err != nil {
			slog.Error("batch collector failed", "error", err)
			stop()
			failed = true
		}
	})

	wg.Wait()

	if failed {
		return app.ExitFailure
	}

	return 0
}

func generators(ctx context.Context, client *shim.Client, ds sampling.Combined, book *Book, output chan<- shim.Position) error {
	key, err := client.RequestOpeningKey(ctx)
	if err != nil {
		return err
	}

	var tb *Tablebase
	if clientConfig.TBCorrect {
		tb, err = NewTablebase(clientConfig.TBPath)
		if err != nil {
			return err
		}
		defer tb.Close()
	}

	wg := sync.WaitGroup{}

	for range clientConfig.Threads {
		rnd := rand.New(rand.NewPCG(key, uint64(time.Now().Nanosecond())))
		s := search.New(1 * transp.MegaBytes)
		og := NewOpeningGen(&clientConfig, s, rnd, book)
		gg := NewGameGen(s, &clientConfig, tb, ds)

		wg.Go(func() {
			for {
				s.Clear()

				opening := og.Opening(ctx)
				if opening == nil {
					return
				}

				positions := gg.Game(ctx, opening)
				if positions == nil {
					return
				}

				gamesTotal.Inc()

				if clientConfig.SamplePerGame > 0 {
					positions = selectPositions(positions, buckets.Snapshot(), clientConfig.SamplePerGame, rnd)
				}

				for _, position := range positions {
					select {
					case output <- position:
					case <-ctx.Done():
						return
					}
				}
			}
		})
	}

	wg.Wait()

	return nil
}

func batchCollector(ctx context.Context, client *shim.Client, input <-chan shim.Position) error {
	positions := shim.Positions{Positions: make([]shim.Position, 0)}

	for {
		positions.Positions = positions.Positions[:0]
		for len(positions.Positions) <= BatchMaxPositions {
			select {

			case position := <-input:
				positions.Positions = append(positions.Positions, position)

			case <-time.After(BatchCollectDurationMs * time.Millisecond):
				goto End

			case <-ctx.Done():
				return nil
			}
		}
	End:

		snap, err := client.SendPositions(ctx, positions)
		if err != nil {
			return err
		}

		if err := buckets.Update(snap); err != nil {
			return err
		}

		positionsPushed.Add(float64(len(positions.Positions)))
	}
}
