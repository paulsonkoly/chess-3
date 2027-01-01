package client

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/move"
	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/tools/datagen/sampling"
	"github.com/paulsonkoly/chess-3/tools/datagen/shim"
)

type GameGen struct {
	search     *search.Search
	positions  []shim.Position
	reversals  []reversal
	recordedAt []int
	config     *ClientConfig
	tb         *Tablebase
	ds         []sampling.Discretiser
}

type reversal struct {
	bm  move.Move
	rev board.Reverse
}

func NewGameGen(search *search.Search, config *ClientConfig, tb *Tablebase, ds []sampling.Discretiser) *GameGen {
	return &GameGen{
		positions: make([]shim.Position, 0),
		search:    search,
		config:    config,
		tb:        tb,
		ds:        ds,
	}
}

func winWDL(c chess.Color) shim.WDL {
	if c == chess.White {
		return shim.WhiteWins
	}
	return shim.BlackWins
}

func (gg *GameGen) filtered(b *board.Board, bm move.Move, score chess.Score) (prometheus.Counter, bool) {
	if bm != 0 && gg.config.FilterNoisy &&
		(bm.Promo() != chess.NoPiece || b.SquaresToPiece[bm.To()] != chess.NoPiece) {
		return filteredNoisy, true
	}

	if gg.config.FilterMate && score.IsMate() {
		return filteredMate, true
	}

	if gg.config.FilterInCheck && b.InCheck(b.STM) {
		return filteredInCheck, true
	}

	return nil, false
}

func (gg *GameGen) Game(ctx context.Context, b *board.Board) []shim.Position {
	gg.positions = gg.positions[:0]
	gg.reversals = gg.reversals[:0]
	gg.recordedAt = gg.recordedAt[:0]
	drawCounter := 0
	winCounter := 0
	var winSide chess.Color

	var result shim.WDL

	for moveCounter := 0; ; moveCounter++ {
		score, bm, _ := gg.search.Go(b,
			search.WithSoftNodes(gg.config.SoftNodes),
			search.WithNodes(gg.config.HardNodes),
			search.WithStop(ctx.Done()),
			search.WithOutput(nil))

		if ctx.Err() != nil {
			return nil
		}

		if filtered, skip := gg.filtered(b, bm, score); skip {
			filtered.Inc()
		} else {
			gg.positions = append(gg.positions, shim.Position{BM: bm, Score: score})
			gg.recordedAt = append(gg.recordedAt, len(gg.reversals))
		}

		if bm == 0 {
			if b.InCheck(b.STM) {
				result = winWDL(b.STM.Flip())
			} else {
				result = shim.Draw
			}
			break
		}

		drawMargin := chess.Score(gg.config.DrawMargin)
		if gg.config.Draw && moveCounter >= gg.config.DrawAfter && -drawMargin <= score && score <= drawMargin {
			drawCounter++
		} else {
			drawCounter = 0
		}

		if gg.config.Draw && drawCounter >= gg.config.DrawCount {
			result = shim.Draw
			break
		}

		if gg.config.Win && moveCounter >= gg.config.WinAfter {
			winMargin := chess.Score(gg.config.WinMargin)
			ahead := b.STM
			if score < -winMargin {
				ahead = b.STM.Flip()
			}

			switch {
			case -winMargin <= score && score <= winMargin:
				winCounter = 0
			case winCounter > 0 && ahead != winSide:
				winSide = ahead
				winCounter = 1
			default:
				winSide = ahead
				winCounter++
			}
		}

		if gg.config.Win && winCounter > 0 && winCounter >= gg.config.WinCount {
			result = winWDL(winSide)
			break
		}

		rev := b.MakeMove(bm)
		gg.reversals = append(gg.reversals, reversal{bm: bm, rev: rev})
	}

	gg.annotate(b, result)

	return gg.positions
}

func (gg *GameGen) annotate(b *board.Board, result shim.WDL) {
	n := len(gg.ds)
	if n > 0 {
		bins := make([]int, len(gg.positions)*n)
		for i := range gg.positions {
			gg.positions[i].Buckets = bins[i*n : (i+1)*n]
		}
	}

	j := len(gg.reversals)
	for i := len(gg.positions) - 1; i >= 0; i-- {
		for j > gg.recordedAt[i] {
			j--
			u := gg.reversals[j]
			b.UndoMove(u.bm, u.rev)
		}

		wdl := result
		if gg.tb != nil {
			if probed, err := gg.tb.Lookup(b); err == nil {
				wdl = probed
			}
		}
		b.ResetFifty()
		gg.positions[i].FEN = b.FEN()
		gg.positions[i].WDL = wdl
		bwdl := sampling.BWDL{B: b, WDL: wdl}
		for d, ds := range gg.ds {
			gg.positions[i].Buckets[d] = ds.Value(bwdl)
		}
	}
}
