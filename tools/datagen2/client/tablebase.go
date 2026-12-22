package client

import (
	"errors"
	"fmt"
	"unsafe"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
)

// #cgo CFLAGS: -std=c99 -I${SRCDIR}/fathom/src
// #include <tbprobe.c>
import "C"

var ErrNoTBHit = errors.New("tablebase: no hit")

type Tablebase struct {
	dir string
}

func NewTablebase(dir string) (*Tablebase, error) {
	cDir := C.CString(dir)
	defer C.free(unsafe.Pointer(cDir))

	if !C.tb_init(cDir) {
		C.tb_free()
		return nil, fmt.Errorf("tablebase: unable to init %s", dir)
	}

	if C.TB_LARGEST == 0 {
		C.tb_free()
		return nil, fmt.Errorf("tablebase: no tablebase files found in %s", dir)
	}

	return &Tablebase{dir: dir}, nil
}

func (tb *Tablebase) Close() {
	C.tb_free()
}

func (tb *Tablebase) Lookup(fen string) (shim.WDL, error) {
	b, err := board.FromFEN(fen)
	if err != nil {
		return shim.Draw, ErrNoTBHit
	}

	if err := b.Valid(); err != nil {
		return shim.Draw, ErrNoTBHit
	}

	res := C.tb_probe_wdl(
		C.uint64_t(b.Colors[chess.White]),
		C.uint64_t(b.Colors[chess.Black]),
		C.uint64_t(b.Pieces[chess.King]),
		C.uint64_t(b.Pieces[chess.Queen]),
		C.uint64_t(b.Pieces[chess.Rook]),
		C.uint64_t(b.Pieces[chess.Bishop]),
		C.uint64_t(b.Pieces[chess.Knight]),
		C.uint64_t(b.Pieces[chess.Pawn]),
		C.unsigned(0),
		C.unsigned(b.Castles),
		C.unsigned(b.EnPassant),
		C.bool(b.STM == chess.White),
	)

	if res == C.TB_RESULT_FAILED {
		return shim.Draw, ErrNoTBHit
	}

	switch wdl := res & C.TB_RESULT_WDL_MASK; wdl {
	case C.TB_DRAW:
		return shim.Draw, nil
	case C.TB_WIN, C.TB_CURSED_WIN:
		return winWDL(b.STM), nil
	default:
		return winWDL(b.STM.Flip()), nil
	}
}
