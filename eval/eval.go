package eval

import (
	"github.com/paulsonkoly/chess-3/board"
	. "github.com/paulsonkoly/chess-3/chess"
)

type Phase byte

const (
	MG = Phase(iota)
	EG

	Phases
)

type Eval struct {
	sp            [Colors][Phases]Score
	scaleFactor   [Colors]Score
	kingAttacks   [Colors][Phases]Score
	attacks       [Colors][Pieces]BitBoard
	cover         [Colors]BitBoard
	pawns         [Colors]Pawns
	kings         [Colors]Kings
	matFuncs      [evalIDs]evalFunc
	pawnCache     []PawnCache
	pawnKingCache []PawnKingCache
	materialCache []MaterialCache
}

type Pawns struct {
	cover      BitBoard
	frontline  BitBoard
	backmost   BitBoard
	frontspan  BitBoard
	neighbourF BitBoard
}

type Kings struct {
	nb BitBoard
	sq Square
}

func New() *Eval {
	e := &Eval{
		pawnCache:     make([]PawnCache, PawnCacheSize),
		pawnKingCache: make([]PawnKingCache, PawnKingCacheSize),
		materialCache: make([]MaterialCache, materialCacheSize),
	}
	e.matFuncs[evalInsufficientID] = evalInsufficient
	e.matFuncs[evalKPvKID] = evalKPvK
	e.matFuncs[evalKBNvKID] = evalKNBvK
	e.matFuncs[evalKBPvKID] = evalKBPvK
	e.matFuncs[evalOCBID] = evalOCB
	e.matFuncs[evalOCBKnightsID] = evalOCBKnights
	e.matFuncs[evalOCBRooksID] = evalOCBRooks
	e.matFuncs[evalKMvKPID] = evalKMvKP
	e.matFuncs[evalKRPvKRID] = evalKRPvKR
	e.matFuncs[evalKRvKNID] = evalKRvKN
	e.matFuncs[evalKRvKBID] = evalKRvKB
	e.matFuncs[evalKRNvKRID] = evalKRNvKR
	e.matFuncs[evalKRBvKRID] = evalKRBvKR
	e.matFuncs[evalPositionalID] = evalPositional
	return e
}

func (e *Eval) Clear() {
	for i := range e.pawnCache {
		e.pawnCache[i] = PawnCache{}
	}

	for i := range e.pawnKingCache {
		e.pawnKingCache[i] = PawnKingCache{}
	}

	for i := range e.materialCache {
		e.materialCache[i] = MaterialCache{}
	}
}

func (e *Eval) Score(b *board.Board, c *CoeffSet) Score {
	return e.material(b, c)
}
