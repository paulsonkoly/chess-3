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
	"github.com/paulsonkoly/chess-3/tools/datagen2/config"
	"github.com/paulsonkoly/chess-3/tools/datagen2/sampling"
	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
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
	config.Config
	Threads int

	SoftNodes int
	HardNodes int

	Draw       bool // TODO: 0 disables?
	DrawAfter  int
	DrawMargin int
	DrawCount  int

	Win       bool // TODO: 0 disables?
	WinAfter  int
	WinMargin int
	WinCount  int

	OpeningDepth  int
	OpeningMargin int

	FilterNoisy   bool
	FilterMate    bool
	FilterInCheck bool

	SamplePerGame int

	TBPath string

	samplePhase     bool
	sampleOutcome   bool
	sampleImbalance bool
}

var clientConfig ClientConfig

func Run(config *config.Config, args []string) int {
	cFlags := flag.NewFlagSet("client", flag.ExitOnError)
	cFlags.IntVar(
		&clientConfig.Threads,
		"threads",
		runtime.NumCPU(),
		"Number of working threads. 0 is num cpus.")

	cFlags.IntVar(&clientConfig.SoftNodes, "softNodes", 15_000, "soft node count for search")
	cFlags.IntVar(&clientConfig.HardNodes, "hardNodes", 8_000_000, "hard node count for search")

	cFlags.BoolVar(&clientConfig.Draw, "draw", true, "enable draw adjudication")
	cFlags.IntVar(&clientConfig.DrawAfter, "drawAfter", 40, "enables draw adjudication after this many moves")
	cFlags.IntVar(&clientConfig.DrawMargin, "drawMargin", 20, "position considered draw with this margin in adjudication (cp)")
	cFlags.IntVar(&clientConfig.DrawCount, "drawCount", 4, "number of positions drawn back to back for adjudication")

	cFlags.BoolVar(&clientConfig.Win, "win", true, "enable win adjudication")
	cFlags.IntVar(&clientConfig.WinAfter, "winAfter", 40, "enables win adjudication after this many moves")
	cFlags.IntVar(&clientConfig.WinMargin, "winMargin", 600, "positions considered win with this margin in adjudication (cp)")
	cFlags.IntVar(&clientConfig.WinCount, "winCount", 4, "number of positions won back to back for adjudication")

	cFlags.IntVar(&clientConfig.OpeningDepth, "openingDepth", 8, "number of random generated opening moves")
	cFlags.IntVar(&clientConfig.OpeningMargin, "openingMargin", -1, "margin for what's considered to be balanced opening, -1 to disable (cp)")

	cFlags.BoolVar(&clientConfig.FilterNoisy, "filterNoisy", true, "omit noisy positions (captures, promotions) from the output")
	cFlags.BoolVar(&clientConfig.FilterMate, "filterMate", true, "omit positions with a mate score from the output")
	cFlags.BoolVar(&clientConfig.FilterInCheck, "filterInCheck", true, "omit positions where the side to move is in check from the output")

	cFlags.StringVar(&clientConfig.TBPath, "tbPath", "", "path to the syzygy tablebase directory for WDL correction, empty to disable")

	cFlags.IntVar(&clientConfig.SamplePerGame, "samplePerGame", 15, "sample this many positions per game, 0 disables")

	flag.BoolVar(&clientConfig.samplePhase, "samplePhase", true, "sample positions for game phase")
	flag.BoolVar(&clientConfig.sampleOutcome, "sampleOutcome", true, "sample positions for outcome")
	flag.BoolVar(&clientConfig.sampleImbalance, "sampleImbalance", false, "sample positions for material imbalance")

	cFlags.Parse(args)

	// TODO : validate cmd line arguments.

	clientConfig.Config = *config

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ds := make([]sampling.Discretiser, 0)

	if clientConfig.sampleImbalance {
		ds = append(ds, sampling.Imbalance{})
	}
	if clientConfig.samplePhase {
		ds = append(ds, sampling.Phase{})
	}
	if clientConfig.sampleOutcome {
		ds = append(ds, sampling.Outcome{})
	}

	combined := sampling.NewCombined(ds...)
	buckets = Buckets{counters: make([]int, combined.Dim())}

	if config.MetricsPort != 0 {
		metricsLis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", config.Host, config.MetricsPort))
		if err != nil {
			panic(err)
		}

		go func() {
			if err := http.Serve(metricsLis, promhttp.Handler()); err != nil && !errors.Is(err, net.ErrClosed) {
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

	client, err := shim.NewClient(config.Host, config.GrpcPort)
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			panic(err)
		}
	}()

	wg.Go(func() {
		if err := generators(ctx, client, combined, positions); err != nil {
			panic(err)
		}
	})

	wg.Go(func() {
		if err := batchCollector(ctx, client, positions); err != nil {
			panic(err)
		}
	})

	wg.Wait()

	return 0
}

func generators(ctx context.Context, client *shim.Client, ds sampling.Combined, output chan<- shim.Position) error {
	key, err := client.RequestOpeningKey(ctx)
	if err != nil {
		return err
	}

	var tb *Tablebase
	if clientConfig.TBPath != "" {
		tb, err = NewTablebase(clientConfig.TBPath)
		if err != nil {
			return err
		}
		defer tb.Close()
	}

	wg := sync.WaitGroup{}

	for range clientConfig.Threads {
		// TODO if we need uint64, let's thread uint64 from the beginning
		rnd := rand.New(rand.NewPCG(uint64(key), uint64(time.Now().Nanosecond())))
		s := search.New(1 * transp.MegaBytes)
		og := NewOpeningGen(&clientConfig, s, rnd)
		gg := NewGameGen(s, &clientConfig, tb, ds)

		for {
			opening := og.Opening(ctx)
			if opening == nil {
				return nil
			}

			positions := gg.Game(ctx, opening)
			if positions == nil {
				return nil
			}

			gamesTotal.Inc()

			if clientConfig.SamplePerGame > 0 {
				positions = selectPositions(positions, buckets.Snapshot(), clientConfig.SamplePerGame, rnd)
			}

			for _, position := range positions {
				select {
				case output <- position:
				case <-ctx.Done():
					return nil
				}
			}
		}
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
