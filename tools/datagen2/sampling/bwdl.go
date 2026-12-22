package sampling

import (
	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
)

type BWDL struct {
	B   *board.Board
	WDL shim.WDL
}
