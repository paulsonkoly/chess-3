package client

import (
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
}

func NewOpeningGen(search *search.Search, rnd *rand.Rand) *OpeningGen {
	return &OpeningGen{
		rnd:    rnd,
		ms:     move.NewStore(),
		search: search,
	}
}

func (og *OpeningGen) Opening() *board.Board {
	var b *board.Board

Retry:
	for {
		og.ms.Clear()
		b = board.StartPos()

		for range clientConfig.openingDepth {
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

		if clientConfig.openingMargin != -1 {

			score, _, _ := og.search.Go(b,
				search.WithSoftNodes(clientConfig.softNodes),
				search.WithNodes(clientConfig.hardNodes),
				search.WithOutput(nil))

			openingMargin := chess.Score(clientConfig.openingMargin)
			if -openingMargin <= score && score <= openingMargin {
				return b
			}
		} else {
			return b
		}
	}
}
