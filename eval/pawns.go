package eval

import (
	"github.com/paulsonkoly/chess-3/attacks"
	"github.com/paulsonkoly/chess-3/board"
	. "github.com/paulsonkoly/chess-3/chess"
)

func (p *Pawns) calc(b *board.Board, color Color) {
	pawns := b.Colors[color] & b.Pieces[Pawn]

	frontfill := frontFill(pawns, color)
	p.frontspan = attacks.PawnSinglePushMoves(frontfill, color)
	rearSpan := attacks.PawnSinglePushMoves(frontFill(pawns, color.Flip()), color.Flip())

	files := pawns | p.frontspan | rearSpan
	p.neighbourF = ((files & ^AFileBB) >> 1) | ((files & ^HFileBB) << 1)

	p.frontline = ^rearSpan & pawns
	p.cover = attacks.PawnCaptureMoves(frontfill, color)
}

const PawnCacheSize = 16 * 1024

type PawnCache struct {
	hash  board.Hash
	accum [Colors]ScorePair
}

func (e *Eval) addPawns(b *board.Board, c *CoeffSet) {
	e.addPassers(b, c)

	var accum [Colors]ScorePair

	// tuner:off
	hash := b.Hashes().Pawn

	if e.pawnCache[hash%PawnCacheSize].hash == hash {
		entry := &e.pawnCache[hash%PawnCacheSize].accum
		e.sp[White] = e.sp[White].Add(entry[White])
		e.sp[Black] = e.sp[Black].Add(entry[Black])
		return
	}
	// tuner:on

	for color := range Colors {
		pawns := b.Colors[color] & b.Pieces[Pawn]

		dblCnt := e.doubledPawns(pawns, color).Count()
		accum[color] = accum[color].Add(c.DoubledPawns.Mul(dblCnt) )

		isoCnt := e.isolatedPawns(pawns, color).Count()
		accum[color] = accum[color].Add(c.IsolatedPawns.Mul(isoCnt))

		for phalanxes := ((pawns & ^AFileBB) >> 1) & pawns; phalanxes != 0; phalanxes &= phalanxes - 1 {
			rank := phalanxes.LowestSet().Rank().FromPerspectiveOf(color)
			accum[color] = accum[color].Add(c.Phalanx[rank])
		}

		for passers := e.passers(color); passers != 0; passers &= passers - 1 {
			sq := passers.LowestSet()

			rank := sq.Rank().FromPerspectiveOf(color)

			passer := passers & -passers

			// if protected passers add protection bonus
			if passer&e.attacks[color][Pawn] != 0 {
				accum[color] = accum[color].Add(c.ProtectedPasser)
			}

			accum[color] = accum[color].Add(c.PasserRank[rank-1])
		}

		for pieces := pawns; pieces != 0; pieces &= pieces - 1 {
			sq := pieces.LowestSet()

			if color == White {
				sq ^= 56 // upside down
			}

			accum[color] = accum[color].Add(c.PSqT[Pawn-1][sq])
			accum[color] = accum[color].Add(c.PieceValues[Pawn])
		}
	}

	e.sp[White] = e.sp[White].Add(accum[White])
	e.sp[Black] = e.sp[Black].Add(accum[Black])

	// tuner:off
	e.pawnCache[hash%PawnCacheSize].hash = hash
	e.pawnCache[hash%PawnCacheSize].accum[White] = accum[White]
	e.pawnCache[hash%PawnCacheSize].accum[Black] = accum[Black]
	// tuner:on
}

func (e *Eval) addPassers(b *board.Board, c *CoeffSet) {
	// KPR, KPNB
	if b.Pieces[Knight]|b.Pieces[Bishop]|b.Pieces[Queen] == 0 || b.Pieces[Rook]|b.Pieces[Queen] == 0 {

		for color := range Colors {

			if passers := e.passers(color); passers.One() {
				sq := passers.LowestSet()

				qSq := SquareAt(sq.File(), EighthRank.FromPerspectiveOf(color))

				kingDist := Chebyshev(qSq, e.kings[color.Flip()].sq) - Chebyshev(qSq, e.kings[color].sq)
				e.sp[color] = e.sp[color].Add(c.PasserKingDist.Mul(kingDist))
			}
		}
	}
}

// passers are pawns not stoppable by enemy pawns without them changing file.
func (e *Eval) passers(color Color) BitBoard {
	return e.pawns[color].frontline & ^(e.pawns[color.Flip()].frontspan | (e.pawns[color.Flip()].cover))
}

// doubledPawns are pawns that have a friendly further advanced pawn on the same file.
func (e *Eval) doubledPawns(pawns BitBoard, color Color) BitBoard {
	return pawns &^ e.pawns[color].frontline
}

// isolatedPawns are pawns not having any friendly pawn on adjacent files.
func (e *Eval) isolatedPawns(pawns BitBoard, color Color) BitBoard {
	return pawns &^ e.pawns[color].neighbourF
}

// outposts are squares defended by our pawns and not attackable by any enemy pawn.
func (e *Eval) outposts(color Color) BitBoard {
	return ^e.pawns[color.Flip()].cover & e.attacks[color][Pawn]
}

func (e *Eval) addPawnlessFlank(b *board.Board, c *CoeffSet) {
	pawns := b.Pieces[Pawn]
	for color := range Colors {
		if FileCluster(e.kings[color].sq.File())&pawns == 0 {
			e.sp[color] = e.sp[color].Add(c.PawnlessFlank)
		}
	}
}

func frontFill(b BitBoard, color Color) BitBoard {
	switch color {
	case White:
		b |= b << 8
		b |= b << 16
		b |= b << 32

	case Black:
		b |= b >> 8
		b |= b >> 16
		b |= b >> 32
	}

	return b
}
