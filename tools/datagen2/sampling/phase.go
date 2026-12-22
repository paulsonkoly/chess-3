package sampling

import (
	"fmt"

	"github.com/paulsonkoly/chess-3/chess"
)

type Phase struct {}

func (p Phase) Dim() int { return 78 / 18 }

func (p Phase) Value(datum any) int {
	if bwdl, ok := datum.(BWDL); ok {

		pieceCnt := 0
		for pt := chess.Pawn; pt < chess.King; pt++ {
			pieceCnt += bwdl.b.Pieces[pt].Count() * (pieceValues[pt])
		}
		pieceCnt /= 18
		// merge extreme top (partial) bucket into the previous because there
		// are not enough samples there. Even with a divisor of 78 the top
		// buckets are very sparse in the other features
		pieceCnt = min(pieceCnt, 78/18-1)
		return pieceCnt
	} else {
		panic(fmt.Sprintf("%T is not *board.Board", datum))
	}
}
