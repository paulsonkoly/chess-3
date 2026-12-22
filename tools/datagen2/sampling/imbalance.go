package sampling

import (
	"fmt"

	"github.com/paulsonkoly/chess-3/chess"
)

var pieceValues = [...]int{0, 1, 3, 3, 5, 9}

type Imbalance struct {}

func (i Imbalance) Dim() int { return 2 }

func (i Imbalance) Value(datum any) int {
	if bwdl, ok := datum.(BWDL); ok {

		whitePieces := 0
		for pt := chess.Pawn; pt < chess.King; pt++ {
			whitePieces += int(bwdl.B.Counts[chess.White][pt]) * (pieceValues[pt])
		}
		blackPieces := 0
		for pt := chess.Pawn; pt < chess.King; pt++ {
			blackPieces += int(bwdl.B.Counts[chess.Black][pt]) * (pieceValues[pt])
		}
		diff := chess.Abs(whitePieces - blackPieces)
		return chess.Clamp(diff, 0, 1)
	} else {
		panic(fmt.Sprintf("%T is not *board.Board", datum))
	}
}
