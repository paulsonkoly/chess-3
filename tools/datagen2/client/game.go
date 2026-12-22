package client

import (
	"context"
	"math/rand/v2"
	"time"

	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
	"github.com/paulsonkoly/chess-3/transp"
)

type GameGen struct {
	rnd *rand.Rand
}

func NewGameGen(key int64) * GameGen {
	return &GameGen{
		rnd: rand.New(rand.NewPCG(uint64(key), uint64(time.Now().Nanosecond()))),
	}
}

func (gg * GameGen)Games(ctx context.Context, output chan <- shim.Position) {
	positions := make([]shim.Position, 0)
	s := search.New(1 * transp.MegaBytes)
	og := NewOpeningGen(&clientConfig, s, gg.rnd)

	for {

		b := og.Opening()

		positions = positions[0:]
		drawCounter := 0
		winCounter := 0
		var winSign int

		for moveCounter := 0; ; moveCounter++ {
			score, bm, _ := s.Go(b,
				search.WithSoftNodes(clientConfig.SoftNodes),
				search.WithNodes(clientConfig.HardNodes),
				search.WithOutput(nil))

			positions = append(positions, shim.Position{FEN: b.FEN(), BM: bm, Score: score})

			if bm == 0 {
				break
			}

			drawMargin := chess.Score(clientConfig.DrawMargin)
			if clientConfig.Draw && moveCounter >= clientConfig.DrawAfter && -drawMargin <= score && score <= drawMargin {
				drawCounter++
			} else {
				drawCounter = 0
			}

			if drawCounter >= clientConfig.DrawCount {
				break
			}

			if clientConfig.Win && moveCounter >= clientConfig.WinAfter {
				winMargin := chess.Score(clientConfig.WinMargin)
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

			if winCounter >= clientConfig.WinCount {
				break
			}

			b.MakeMove(bm)
		}

		// 3. TB correct WDL
		// 4. filter
		buckets.RLock()
		buckets.RUnlock()

		for _, position := range positions {
			output <- position
		}
	}
}
