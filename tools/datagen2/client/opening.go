package client

import (
	"context"
	"log/slog"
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
	config *ClientConfig
	book   *Book
}

func NewOpeningGen(config *ClientConfig, search *search.Search, rnd *rand.Rand, book *Book) *OpeningGen {
	return &OpeningGen{
		rnd:    rnd,
		ms:     move.NewStore(),
		search: search,
		config: config,
		book:   book,
	}
}

func (og *OpeningGen) Opening(ctx context.Context) *board.Board {
	if og.book != nil {
		return og.BookOpening(ctx)
	}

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

// BookOpening picks a seeded random book position and plays OpeningDepth
// random legal moves from it to deduplicate games started from the same entry.
// The opening margin check is skipped, it is meaningless on lopsided endgame
// positions. Returns nil when ctx is cancelled.
func (og *OpeningGen) BookOpening(ctx context.Context) *board.Board {
	for {
		if ctx.Err() != nil {
			return nil
		}

		fen := og.book.fen(og.rnd)

		for {
			if ctx.Err() != nil {
				return nil
			}

			b, err := board.FromFEN(fen)
			if err != nil {
				// every position is validated at load time, the book does not
				// change at runtime
				slog.Error("opening book position failed to parse", "error", err)
				return nil
			}

			if og.playout(b) {
				return b
			}
		}
	}
}

// playout plays OpeningDepth seeded random legal moves from b in place. A move
// that leaves its mover in check restarts the whole walk, a position that
// runs out of legal moves before the depth is exhausted is kept as is.
func (og *OpeningGen) playout(b *board.Board) bool {
	og.ms.Clear()

	for range og.config.OpeningDepth {
		og.ms.Push()
		movegen.Noisy(og.ms, b)
		movegen.Quiet(og.ms, b)
		moves := og.ms.Frame()

		if len(moves) < 1 {
			return true
		}

		// TODO key
		m := moves[og.rnd.IntN(len(moves))].Move
		b.MakeMove(m)
		if b.InCheck(b.STM.Flip()) { // pseudo legality check
			return false
		}
	}

	return true
}
