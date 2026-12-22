package client

import (
	"context"
	"flag"
	"runtime"
	"sync"
	"time"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/tools/datagen2/config"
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
	threads    int
	softNodes  int
	hardNodes  int
	draw       bool // TODO: 0 disables?
	drawAfter  int
	drawMargin int
	drawCount  int
	win        bool // TODO: 0 disables?
	winAfter   int
	winMargin  int
	winCount   int
}

var clientConfig ClientConfig

type Buckets struct {
	// stuff
	sync.RWMutex
}

var buckets Buckets

func Run(config *config.Config, args []string) int {
	cFlags := flag.NewFlagSet("client", flag.ExitOnError)
	cFlags.IntVar(
		&clientConfig.threads,
		"threads",
		runtime.NumCPU(),
		"Number of working threads. 0 is num cpus.")

	cFlags.IntVar(&clientConfig.softNodes, "softNodes", 15_000, "soft node count for search")
	cFlags.IntVar(&clientConfig.hardNodes, "hardNodes", 8_000_000, "hard node count for search")

	cFlags.BoolVar(&clientConfig.draw, "draw", true, "enable draw adjudication")
	cFlags.IntVar(&clientConfig.drawAfter, "drawAfter", 40, "enables draw adjudication after this many moves")
	cFlags.IntVar(&clientConfig.drawMargin, "drawMargin", 20, "position considered draw with this margin in adjudication (cp)")
	cFlags.IntVar(&clientConfig.drawCount, "drawCount", 4, "number of positions drawn back to back for adjudication")

	cFlags.BoolVar(&clientConfig.win, "win", true, "enable win adjudication")
	cFlags.IntVar(&clientConfig.winAfter, "winAfter", 40, "enables win adjudication after this many moves")
	cFlags.IntVar(&clientConfig.winMargin, "winMargin", 600, "positions considered win with this margin in adjudication (cp)")
	cFlags.IntVar(&clientConfig.winCount, "winCount", 4, "number of positions won back to back for adjudication")

	cFlags.Parse(args)

	clientConfig.Config = *config

	wg := sync.WaitGroup{}

	ctx := context.Background()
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
		if err := generators(ctx, client, positions); err != nil {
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

func generators(ctx context.Context, client *shim.Client, output chan<- shim.Position) error {
	key, err := client.RequestOpeningKey(ctx)
	if err != nil {
		return err
	}

	wg := sync.WaitGroup{}

	for range clientConfig.threads {
		wg.Go(func() {
			games(ctx, key, output)
		})
	}

	wg.Wait()

	return nil
}

func games(ctx context.Context, key int64, output chan<- shim.Position) {
	positions := make([]shim.Position, 0)
	s := search.New(1 * transp.MegaBytes)

	for { // games
		// 1. generate opening based on key
		b := &board.Board{}

		// 2. play game based on opening
		positions = positions[0:]
		drawCounter := 0
		winCounter := 0
		var winSign int

		for moveCounter := 0; ; moveCounter++ {
			score, bm, _ := s.Go(b,
				search.WithSoftNodes(clientConfig.softNodes),
				search.WithNodes(clientConfig.hardNodes),
				search.WithOutput(nil))

			positions = append(positions, shim.Position{FEN: b.FEN(), BM: bm, Score: score})

			if bm == 0 {
				break
			}

			drawMargin := chess.Score(clientConfig.drawMargin)
			if clientConfig.draw && moveCounter >= clientConfig.drawAfter && -drawMargin <= score && score <= drawMargin {
				drawCounter++
			} else {
				drawCounter = 0
			}

			if drawCounter >= clientConfig.drawCount {
				break
			}

			if clientConfig.win && moveCounter >= clientConfig.winAfter {
				winMargin := chess.Score(clientConfig.winMargin)
				if winCounter == 0 {
					// determine the side winning on the first detection
					switch {
					case score < -winMargin:
						winCounter++
					case score > winMargin:
						winCounter++
						winSign = -1
					}
				} else {
					if score > winMargin {
						winCounter++
						winSign *= -1
					} else {
						winCounter = 0
						winSign = 1
					}
				}
			}

			if winCounter >= clientConfig.winCount {
				break
			}

			b.MakeMove(bm)
		}

		// 3. TB correct WDL
		// 4. filter
		buckets.RLock()
		buckets.RUnlock()
		// 5. send positions on merged channel
	}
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

		_, err := client.SendPositions(ctx, positions)
		if err != nil {
			return err
		}

		buckets.Lock()
		// TODO update bucket stats
		buckets.Unlock()
	}
}
