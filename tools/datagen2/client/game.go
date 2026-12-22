package client

import (
	"context"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/move"
	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
)

type GameGen struct {
	search    *search.Search
	positions []shim.Position
	config    *ClientConfig
}

func NewGameGen(search *search.Search, config *ClientConfig) *GameGen {
	return &GameGen{
		positions: make([]shim.Position, 0),
		search:    search,
		config:    config,
	}
}

func winWDL(c chess.Color) shim.WDL {
	if c == chess.White {
		return shim.WhiteWins
	}
	return shim.BlackWins
}

func (gg *GameGen) filtered(b *board.Board, bm move.Move, score chess.Score) bool {
	if bm != 0 && gg.config.FilterNoisy &&
		(bm.Promo() != chess.NoPiece || b.SquaresToPiece[bm.To()] != chess.NoPiece) {
		return true
	}

	if gg.config.FilterMate && score.IsMate() {
		return true
	}

	if gg.config.FilterInCheck && b.InCheck(b.STM) {
		return true
	}

	return false
}

func (gg *GameGen) Game(ctx context.Context, b *board.Board) []shim.Position {
	gg.positions = gg.positions[0:]
	drawCounter := 0
	winCounter := 0
	var winSide chess.Color

	var result shim.WDL

	for moveCounter := 0; ; moveCounter++ {
		score, bm, _ := gg.search.Go(b,
			search.WithSoftNodes(gg.config.SoftNodes),
			search.WithNodes(gg.config.HardNodes),
			search.WithOutput(nil))

		if !gg.filtered(b, bm, score) {
			gg.positions = append(gg.positions, shim.Position{FEN: b.FEN(), BM: bm, Score: score})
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

		b.MakeMove(bm)
	}

	for i := range gg.positions {
		gg.positions[i].WDL = result
	}

	return gg.positions
}
