package client

import (
	"context"
	"math/rand/v2"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/move"
	"github.com/paulsonkoly/chess-3/movegen"
	"github.com/paulsonkoly/chess-3/search"
)

type OpeningGen struct {
	rnd    *rand.Rand
	ms     *move.Store
	search *search.Search
	config * ClientConfig
}

func NewOpeningGen(config *ClientConfig, search *search.Search, rnd *rand.Rand) *OpeningGen {
	return &OpeningGen{
		rnd:    rnd,
		ms:     move.NewStore(),
		search: search,
		config: config,
	}
}

func (og *OpeningGen) Opening(ctx context.Context) *board.Board {
	var b *board.Board

Retry:
	for {
		if ctx.Err() != nil {
			return nil
		}

		og.ms.Clear()
		b = board.StartPos()

		for range og.config.OpeningDepth {
			og.ms.Push()
			movegen.Noisy(og.ms, b)
			movegen.Quiet(og.ms, b)
			moves := og.ms.Frame()

			if len(moves) < 1 {
				goto Retry
			}

			// TODO key
			move := &moves[og.rnd.IntN(len(moves))]
			b.MakeMove(move.Move)
			if b.InCheck(b.STM.Flip()) { // pseudo legality check
				goto Retry
			}
		}

		if og.config.OpeningMargin != -1 {

			score, _, _ := og.search.Go(b,
				search.WithSoftNodes(og.config.SoftNodes),
				search.WithNodes(og.config.HardNodes),
				search.WithStop(ctx.Done()),
				search.WithOutput(nil))

			if ctx.Err() != nil {
				return nil
			}

			openingMargin := chess.Score(og.config.OpeningMargin)
			if -openingMargin <= score && score <= openingMargin {
				return b
			}
		} else {
			return b
		}
	}
}
