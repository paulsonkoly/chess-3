package client

import (
	"context"
	"flag"
	"math/rand/v2"
	"runtime"
	"sync"
	"time"

	"github.com/paulsonkoly/chess-3/tools/datagen2/config"
	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
)

const (
	// BatchMaxPositions controls the maximal number of positions batched together to send to the server.
	BatchMaxPositions = 200 
	// BatchCollectDurationMs is the maximal duration of batch collection in milliseconds.
	BatchCollectDurationMs = 300
)

type ClientConfig struct {
	config.Config
	threads int
}

var clientConfig ClientConfig

func Run(config *config.Config, args []string) int {
	cFlags := flag.NewFlagSet("client", flag.ExitOnError)
	cFlags.IntVar(
		&clientConfig.threads,
		"threads",
		runtime.NumCPU(),
		"Number of working threads. 0 is num cpus.")

	cFlags.Parse(args)

	clientConfig.Config = *config

	wg := sync.WaitGroup{}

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
		if err := games(context.Background(), client); err != nil {
			panic(err)
		}
	})

	wg.Wait()

	return 0
}

func games(ctx context.Context, client shim.Client) error {
	key, err := client.RequestOpeningKey(ctx)
	if err != nil {
		return err
	}

	wg := sync.WaitGroup{}

	for range clientConfig.threads {
		key ^= rand.Int()
		wg.Go(func() {
		})
	}
	return nil
}

func gameLoop(ctx context.Context) {
	for { // games
		// 1. generate opening based on key
		// 2. play game based on opening
		// 3. TB correct WDL
		// 4. filter
		// 5. send positions on merged channel
	}
}

func batchCollector(ctx context.Context, client *shim.Client, input <-chan shim.Position) error {
	positions := shim.Positions{Positions: make([]shim.Position, 0)}

	for {
		positions.Positions = positions.Positions[:0]
		for len(positions.Positions) <= BatchMaxPositions {
			select {

			case position := <- input:
				positions.Positions = append(positions.Positions, position)

			case <-time.After(BatchCollectDurationMs * time.Millisecond):
				goto End

			case <- ctx.Done():
				return nil
			}
		}
		End:

		_, err := client.SendPositions(ctx, positions)
		if err != nil {
			return err
		}

		// 3. update local bucket stats
	}
}
