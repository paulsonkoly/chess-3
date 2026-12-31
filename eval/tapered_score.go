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
	var Scores [Colors]Score
	Scores[White] = LowerScore((LiftScore(e.sp[White].Lo()) * LiftScore(e.scaleFactor[White])) / MaxScaleFactor)
	Scores[Black] = LowerScore((LiftScore(e.sp[Black].Lo()) * LiftScore(e.scaleFactor[Black])) / MaxScaleFactor)

	return Scores[b.STM] - Scores[b.STM.Flip()]
}

func (e *Eval) taperedScore(b *board.Board) Score {
	var Scores [Colors]Score
	Scores[White] = e.sp[White].Hi()
	Scores[Black] = e.sp[Black].Hi()
	mgScore := Scores[b.STM] - Scores[b.STM.Flip()]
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
