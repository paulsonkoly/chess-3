package eval

import (
	"github.com/paulsonkoly/chess-3/board"
	. "github.com/paulsonkoly/chess-3/chess"
)

const (
	// MaxBlend is the sum of pieces on the starting position each piece counted as
	// the corresponding Phase value.
	MaxBlend       = 24
	MaxScaleFactor = 128
)

// Blend is game phase.
var Blend = [...]int{0, 0, 1, 1, 2, 4, 0}

func (e *Eval) scaledScore(b *board.Board) Score {
	// drawishness applied to EG score
	e.sp[White][EG] = LowerScore(LiftScore(e.sp[White][EG]) * LiftScore(e.scaleFactor[White]) / MaxScaleFactor)
	e.sp[Black][EG] = LowerScore(LiftScore(e.sp[Black][EG]) * LiftScore(e.scaleFactor[Black]) / MaxScaleFactor)
	egScore := e.sp[b.STM][EG] - e.sp[b.STM.Flip()][EG]

	return egScore
}

func (e *Eval) taperedScore(b *board.Board) Score {
	mgScore := e.sp[b.STM][MG] - e.sp[b.STM.Flip()][MG]
	egScore := e.scaledScore(b)

	var phase int
	for pType := Pawn; pType <= Queen; pType++ {
		phase += b.Pieces[pType].Count() * Blend[pType]
	}

	mgPhase := Score(min(phase, MaxBlend))
	egPhase := Score(MaxBlend) - mgPhase

	v := LiftScore(mgScore)*LiftScore(mgPhase) + LiftScore(egScore)*LiftScore(egPhase)
	return LowerScore(v / MaxBlend)
}

func (e *Eval) endgameScore(b *board.Board) Score {
	return e.sp[b.STM][EG] - e.sp[b.STM.Flip()][EG]
}
