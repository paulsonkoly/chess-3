package sampling

import "github.com/paulsonkoly/chess-3/chess"

type Phase struct{}

func (p Phase) Dim() int { return 13 }

func (p Phase) Value(bwdl BWDL) int {
	material := 0
	for pt := chess.Pawn; pt < chess.King; pt++ {
		material += bwdl.B.Pieces[pt].Count() * pieceValues[pt]
	}

	switch {
	case material <= 6:
		return 0
	case material >= 73:
		return 12
	default:
		return 1 + (material-7)/6
	}
}
