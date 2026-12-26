package eval

import (
	"github.com/paulsonkoly/chess-3/attacks"
	"github.com/paulsonkoly/chess-3/board"
	. "github.com/paulsonkoly/chess-3/chess"
)

func (e *Eval) addPieceValue(color Color, pType Piece, c *CoeffSet) {
	e.sp[color] = e.sp[color].Add(c.PieceValues[pType])
}

func (e *Eval) addTempo(b *board.Board, c *CoeffSet) {
	e.sp[b.STM] = e.sp[b.STM].Add(c.TempoBonus)
}

func (e *Eval) addBishopPair(b *board.Board, c *CoeffSet) {
	for color := range Colors {
		bishops := b.Counts[color][Bishop]
		pawns := b.Counts[color][Pawn]

		// technically FEN allows more than 8 pawns
		pawns = min(pawns, int16(len(c.BishopPair)-1))

		// this fails in the rare case of having 2 matching colour complex bishops
		if bishops >= 2 {
			sp := S(c.BishopPair[pawns], c.BishopPair[pawns])
			e.sp[color] = e.sp[color].Add(sp)
		}
	}
}

func (e *Eval) addKingNBAttack(color Color, pType Piece, attacks BitBoard, kingNB BitBoard, c *CoeffSet) {
	if kingNB&attacks != 0 {
		e.kingAttacks[color] = e.kingAttacks[color].Add(c.KingAttackPieces[pType-Knight])
	}
}

func (e *Eval) addPSqT(color Color, pType Piece, sq Square, c *CoeffSet) {
	if color == White {
		sq ^= 56 // upside down
	}

	e.sp[color] = e.sp[color].Add(c.PSqT[pType-1][sq])
}

func (e *Eval) addKingAttacks() {
	wKA := e.kingAttacks[White]
	bKA := e.kingAttacks[Black]
	wKaLo := wKA.Lo()
	wKaHi := wKA.Hi()
	bKaLo := bKA.Lo()
	bKaHi := bKA.Hi()

	wKaLo = LowerScore((LiftScore(max(0, wKaLo)) * LiftScore(wKaLo)) / 128)
	wKaHi = LowerScore((LiftScore(max(0, wKaHi)) * LiftScore(wKaHi)) / 128)
	e.sp[White] = e.sp[White].Add(S(wKaHi, wKaLo))

	bKaLo = LowerScore((LiftScore(max(0, bKaLo)) * LiftScore(bKaLo)) / 128)
	bKaHi = LowerScore((LiftScore(max(0, bKaHi)) * LiftScore(bKaHi)) / 128)
	e.sp[Black] = e.sp[Black].Add(S(bKaHi, bKaLo))
}

func (e *Eval) addThreats(b *board.Board, c *CoeffSet) {
	for color := range Colors {
		defended := e.cover[color.Flip()]
		undefendedAttacked := ^defended & e.cover[color]

		// special case safe pawn threats
		safe := ^e.cover[color.Flip()] | e.cover[color]
		pawns := b.Colors[color] & b.Pieces[Pawn]
		spThreatened := attacks.PawnCaptureMoves(safe&pawns, color)
		targets := b.Colors[color.Flip()] &^ b.Pieces[Pawn]

		cnt := (spThreatened & targets).Count()

		e.sp[color] = e.sp[color].Add(c.SafePawnThreats.Mul(cnt))

		lesserAttackers := e.attacks[color][Pawn] & ^spThreatened // pawns to start with, but not double counting safe pawns.

		// defended minors are threatened by pawns, undefended minors are theatened by anything
		threatened := (defended & lesserAttackers) | undefendedAttacked
		minors := (b.Pieces[Knight] | b.Pieces[Bishop]) & b.Colors[color.Flip()]
		cnt = (threatened & minors).Count()

		// defended rooks are threatened by anything but rooks and queens, undefended rooks threatened by anything
		lesserAttackers |= e.attacks[color][Knight] | e.attacks[color][Bishop]
		threatened = (defended & lesserAttackers) | undefendedAttacked
		rooks := b.Pieces[Rook] & b.Colors[color.Flip()]
		cnt += (threatened & rooks).Count()

		// defended queens are threatened by anything but queens, undefended queens threatened by anything
		lesserAttackers |= e.attacks[color][Rook]
		threatened = (defended & lesserAttackers) | undefendedAttacked
		queens := b.Pieces[Queen] & b.Colors[color.Flip()]
		cnt += (threatened & queens).Count()

		e.sp[color] = e.sp[color].Add(c.Threats.Mul(cnt))
	}
}

func (e *Eval) addChecks(b *board.Board, c *CoeffSet) {
	occ := b.Colors[White] | b.Colors[Black]
	// safe checks
	for color := range Colors {
		eKSq := e.kings[color.Flip()].sq
		eCover := e.cover[color.Flip()]
		eKBRays := attacks.BishopMoves(eKSq, occ)
		eKRRays := attacks.RookMoves(eKSq, occ)

		// Queen
		eKAttack := eKBRays | eKRRays
		checks := e.attacks[color][Queen] & eKAttack & ^b.Colors[color]
		sc := (checks &^ eCover).Count()
		uc := (checks & eCover).Count()

		e.kingAttacks[color] = e.kingAttacks[color].Add(c.SafeChecks[Queen-Knight].Mul(sc))
		e.kingAttacks[color] = e.kingAttacks[color].Add(c.UnsafeChecks[Queen-Knight].Mul(uc))

		// Rook
		eKAttack = eKRRays
		checks = e.attacks[color][Rook] & eKAttack & ^b.Colors[color]

		sc = (checks &^ eCover).Count()
		uc = (checks & eCover).Count()

		e.kingAttacks[color] = e.kingAttacks[color].Add(c.SafeChecks[Rook-Knight].Mul(sc))
		e.kingAttacks[color] = e.kingAttacks[color].Add(c.UnsafeChecks[Rook-Knight].Mul(uc))

		// Bishop
		eKAttack = eKBRays
		checks = e.attacks[color][Bishop] & eKAttack & ^b.Colors[color]
		sc = (checks &^ eCover).Count()
		uc = (checks & eCover).Count()

		e.kingAttacks[color] = e.kingAttacks[color].Add(c.SafeChecks[Bishop-Knight].Mul(sc))
		e.kingAttacks[color] = e.kingAttacks[color].Add(c.UnsafeChecks[Bishop-Knight].Mul(uc))

		// Knight
		eKAttack = attacks.KnightMoves(e.kings[color.Flip()].sq)
		checks = e.attacks[color][Knight] & eKAttack & ^b.Colors[color]
		sc = (checks &^ eCover).Count()
		uc = (checks & eCover).Count()

		e.kingAttacks[color] = e.kingAttacks[color].Add(c.SafeChecks[Knight-Knight].Mul(sc))
		e.kingAttacks[color] = e.kingAttacks[color].Add(c.UnsafeChecks[Knight-Knight].Mul(uc))
	}
}

func (e *Eval) addRookMobility(b *board.Board, color Color, attacks BitBoard, c *CoeffSet) {
	mobCnt := (attacks & ^b.Colors[color]).Count()

	e.sp[color] = e.sp[color].Add(c.MobilityRook[mobCnt])

	// connected rooks
	if attacks&b.Pieces[Rook]&b.Colors[color] != 0 {
		e.sp[color] = e.sp[color].Add(c.ConnectedRooks)
	}
}

func (e *Eval) addRookFiles(b *board.Board, color Color, sq Square, c *CoeffSet) {
	file := FileBB(sq.File())

	if file&b.Pieces[Pawn] == 0 {
		e.sp[color] = e.sp[color].Add(c.RookOnOpen)
	} else if file&b.Pieces[Pawn]&b.Colors[color] == 0 {
		e.sp[color] = e.sp[color].Add(c.RookOnSemiOpen)
	}
}

func (e *Eval) addBishopMobility(b *board.Board, color Color, attacks BitBoard, c *CoeffSet) {

	mobCnt := (attacks & ^b.Colors[color]).Count()

	e.sp[color] = e.sp[color].Add(c.MobilityBishop[mobCnt])
}

func (e *Eval) addBishopOutposts(color Color, sq Square, outposts BitBoard, c *CoeffSet) {
	rank := sq.Rank().FromPerspectiveOf(color)
	if sq.BB()&outposts != 0 && FourthRank <= rank && rank <= SixthRank {
		e.sp[color] = e.sp[color].Add(c.BishopOutpost)
	}
}

func (e *Eval) addKnightBehindPawn(b *board.Board, color Color, c *CoeffSet) {
	pawnMask := attacks.PawnSinglePushMoves(b.Pieces[Pawn], color.Flip())
	knights := b.Pieces[Knight] & b.Colors[color]
	cnt := (pawnMask & knights).Count()

	e.sp[color] = e.sp[color].Add(c.KnightBehindPawn.Mul(cnt))
}

func (e *Eval) addKnightMobility(b *board.Board, color Color, attacks BitBoard, c *CoeffSet) {
	ePCover := e.attacks[color.Flip()][Pawn]
	mobCnt := (attacks & ^b.Colors[color] & ^ePCover).Count()
	e.sp[color] = e.sp[color].Add(c.MobilityKnight[mobCnt])
}

// the player's side of the board with the extra 2 central squares included at
// enemy side.
var sideOfBoard = [2]BitBoard{0x00000018_ffffffff, 0xffffffff_18000000}

func (e *Eval) addKnightOutposts(color Color, sq Square, outposts BitBoard, c *CoeffSet) {
	outposts &= sideOfBoard[color.Flip()]
	// calculate knight outputs
	if sq.BB()&outposts != 0 {
		// the hole square is from the enemy's perspective, white's in black's territory
		if color == White {
			sq ^= 56
		}
		e.sp[color] = e.sp[color].Add(c.KnightOutpost[sq])
	}
}
