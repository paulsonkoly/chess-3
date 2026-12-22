package sampling

import (
	"fmt"
)

type Outcome struct{}

func (o Outcome) Dim() int { return 3 }

func (o Outcome) Value(datum any) int {
	if b, ok := datum.(BWDL); ok {
		return int(b.wdl)
	} else {
		panic(fmt.Sprintf("%T is not *board.Board", datum))
	}
}
