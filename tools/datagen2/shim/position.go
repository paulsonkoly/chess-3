package shim

import (
	"github.com/paulsonkoly/chess-3/move"
	"github.com/paulsonkoly/chess-3/chess"
)

type Positions struct {
	Positions []Position
}

type Position struct {
	FEN   string
	BM    move.Move
	Score chess.Score
	WDL   WDL
	BinIx int
}

type WDL byte

const (
	Draw = WDL(iota)
	WhiteWins
	BlackWins
)

