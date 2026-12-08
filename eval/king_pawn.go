package eval

import (
	"github.com/paulsonkoly/chess-3/board"
	. "github.com/paulsonkoly/chess-3/chess"
)

const PawnKingCacheSize = 16 * 1024

type PawnKingCache struct {
	hash  board.Hash
	accum [Colors]Score
}

func (e *Eval[T]) addStormShelter(b *board.Board, c *CoeffSet[T]) {
	var (
		t     T
		hash  board.Hash
		accum [2]T
	)

	// It is not possible to cache in the tuner as the coeffs are changing, thus
	// score always needs recomputing.
	if _, ok := any(t).(Score); ok {
		wKHash := board.PiecesRand[White][King][e.kings[White].sq]
		bKHash := board.PiecesRand[Black][King][e.kings[Black].sq]
		hash = b.Hashes().Pawn ^ wKHash ^ bKHash

		if e.pawnKingCache[hash%PawnKingCacheSize].hash == hash {
			entry := &e.pawnKingCache[hash%PawnKingCacheSize].accum
			e.kingAttacks[White] += T(entry[White])
			e.kingAttacks[Black] += T(entry[Black])
			return
		}
	}

	oppIx := 0
	if oppositeCastle(b) {
		oppIx = 1
	}

	for color := range Colors {
		them := color.Flip()
		eKing := e.kings[them].sq
		kFile := eKing.File()
		kRank := eKing.Rank().FromPerspectiveOf(them)

		switch shelterIx, shelterKind := shelter(b, them); shelterKind {

		case invalidShelter:
			accum[color] -= c.InvalidShelter

		case smallShelter:
			accum[color] -= c.SmallShelter[shelterIx]

		case normalShelter:
			accum[color] -= c.Shelter[shelterIx]
		}

		frontLine := e.pawns[color].frontline
		theirPawns := b.Colors[them] & b.Pieces[Pawn]

		var central, front, side Coord
		if kFile >= EFile {
			central, front, side = kFile-1, kFile, kFile+1
		} else {
			central, front, side = kFile+1, kFile, kFile-1
		}

		// central
		{
			fileBB := FileBB(central)

			if storm := frontLine & fileBB; storm != 0 {
				pSq := storm.LowestSet()
				pRank := pSq.Rank().FromPerspectiveOf(them)
				dist := pRank - kRank
				if dist >= 0 {
					accum[color] += c.KingStorm[oppIx][0][dist]
				}
			}

			if theirPawns&fileBB == 0 {
				accum[color] += c.KingOpenFile[0]
			}
		}

		// front
		{
			fileBB := FileBB(front)

			if storm := frontLine & fileBB; storm != 0 {
				pSq := storm.LowestSet()
				pRank := pSq.Rank().FromPerspectiveOf(them)
				dist := pRank - kRank
				if dist >= 0 {
					accum[color] += c.KingStorm[oppIx][1][dist]
				}
			}

			if theirPawns&fileBB == 0 {
				accum[color] += c.KingOpenFile[1]
			}
		}

		// side
		{
			if side < 0 || side >= 8 {
				continue
			}
			fileBB := FileBB(side)

			if storm := frontLine & fileBB; storm != 0 {
				pSq := storm.LowestSet()
				pRank := pSq.Rank().FromPerspectiveOf(them)
				dist := pRank - kRank
				if dist >= 0 {
					accum[color] += c.KingStorm[oppIx][2][dist]
				}
			}

			if theirPawns&fileBB == 0 {
				accum[color] += c.KingOpenFile[2]
			}
		}
	}

	e.kingAttacks[White] += accum[White]
	e.kingAttacks[Black] += accum[Black]

	if _, ok := any(t).(Score); ok {
		e.pawnKingCache[hash%PawnKingCacheSize].hash = hash
		e.pawnKingCache[hash%PawnKingCacheSize].accum[White] = Score(accum[White])
		e.pawnKingCache[hash%PawnKingCacheSize].accum[Black] = Score(accum[Black])
	}
}

type shelterKind byte

const (
	invalidShelter = shelterKind(iota)
	smallShelter
	normalShelter
)

// shelter maps the formation of pawns in the kings "porch" area to a unique index.
// In normal case when the king is not on an edge file and not in enemy
// territory these squares comprise of the intersection of the kingfile, king
// neighbouring files with the 2 ranks in front of the king from color
// perspective. The squares where there is a shelter pawn are then packed down
// to a 6-bit index. For the queenside the bit pattern is horizontally
// mirrored. The rank closer to the king is always on less significant bits
// then the rank further away - for black there is a vertical mirror.
//
// Example:
//
//	color: White
//	kingSq: F3
//	porch: E4, F4, G4, E5, F5, G5
//	result 0-5 bit index: 0: E4 1: F4 2: G4 3: E5 4: F5 5: G5
//
// Example2:
//
//	color: Black
//	kingSq: B5
//	porch: A3, B3, C3, A4, B4, C4
//	result 0-5 bit index: 0: C4 1: B4 2: A4 3: C3 4: B3 5: A3
func shelter(b *board.Board, color Color) (int, shelterKind) {
	king := b.Colors[color] & b.Pieces[King]
	kingSq := king.LowestSet()
	pawns := b.Colors[color] & b.Pieces[Pawn]

	var shelter BitBoard
	var kind shelterKind

	switch color {

	case White:
		if king&(SixthRankBB|SeventhRankBB|EighthRankBB) != 0 {
			return 0, invalidShelter
		}

		switch {
		case king&AFileBB != 0:
			kind = smallShelter
			shelter = ((king << 8) & pawns) >> (kingSq + 7)
			shelter |= ((king << 9) & pawns) >> (kingSq + 9)
			shelter |= ((king << 16) & pawns) >> (kingSq + 13)
			shelter |= ((king << 17) & pawns) >> (kingSq + 15)
		case king&HFileBB != 0:
			kind = smallShelter
			shelter = ((king << 7) & pawns) >> (kingSq + 7)
			shelter |= ((king << 8) & pawns) >> (kingSq + 7)
			shelter |= ((king << 15) & pawns) >> (kingSq + 13)
			shelter |= ((king << 16) & pawns) >> (kingSq + 13)
		default:
			kind = normalShelter
			shelter = ((king << 7) & pawns) >> (kingSq + 7)
			shelter |= ((king << 8) & pawns) >> (kingSq + 7)
			shelter |= ((king << 9) & pawns) >> (kingSq + 7)
			shelter |= ((king << 15) & pawns) >> (kingSq + 12)
			shelter |= ((king << 16) & pawns) >> (kingSq + 12)
			shelter |= ((king << 17) & pawns) >> (kingSq + 12)
		}

	case Black:
		if king&(FirstRankBB|SecondRankBB|ThirdRankBB) != 0 {
			return 0, invalidShelter
		}

		switch {
		case king&AFileBB != 0:
			kind = smallShelter
			shelter = ((king >> 7) & pawns) >> (kingSq - 7)
			shelter |= ((king >> 8) & pawns) >> (kingSq - 9)
			shelter |= ((king >> 15) & pawns) >> (kingSq - 17)
			shelter |= ((king >> 16) & pawns) >> (kingSq - 19)
		case king&HFileBB != 0:
			kind = smallShelter
			shelter = ((king >> 8) & pawns) >> (kingSq - 9)
			shelter |= ((king >> 9) & pawns) >> (kingSq - 9)
			shelter |= ((king >> 16) & pawns) >> (kingSq - 19)
			shelter |= ((king >> 17) & pawns) >> (kingSq - 19)
		default:
			kind = normalShelter
			shelter = ((king >> 7) & pawns) >> (kingSq - 9)
			shelter |= ((king >> 8) & pawns) >> (kingSq - 9)
			shelter |= ((king >> 9) & pawns) >> (kingSq - 9)
			shelter |= ((king >> 15) & pawns) >> (kingSq - 20)
			shelter |= ((king >> 16) & pawns) >> (kingSq - 20)
			shelter |= ((king >> 17) & pawns) >> (kingSq - 20)
		}
	}

	if kind == normalShelter && kingSq.File() < EFile {
		// mirror horizontally so the rank towards the centre moves to LSB
		shelter = ((shelter & 1) << 2) |
			(shelter & 2) |
			((shelter & 4) >> 2) |
			((shelter & 8) << 2) |
			(shelter & 16) |
			((shelter & 32) >> 2)
	}

	return int(shelter), kind
}

var (
	wQueenCastle = BitBoardFromSquares(A1, B1, C1, A2, B2)
	wKingCastle  = BitBoardFromSquares(F1, G1, H1, G2, H2)
	bQueenCastle = BitBoardFromSquares(A8, B8, C8, A7, B7)
	bKingCastle  = BitBoardFromSquares(F8, G8, H8, G7, H7)
)

// oppositeCastle determines if kings are castled to opposite sides.
//
// Note: this function doesn't care about castling rights, or if the kings'
// position is reached via castling move or an artificial castle. Instead it
// considers the king castled if it stands on one of a fixed set of squares:
// the two home ranks of the king's flank. C2/F2 (C7/F7 for black) are excluded
// as they are a step closer to the centre and therefore less defensible castle
// king squares. If one king is central the answer is false.
func oppositeCastle(b *board.Board) bool {
	wQueenSide := (b.Pieces[King]&b.Colors[White])&wQueenCastle != 0
	wKingSide := (b.Pieces[King]&b.Colors[White])&wKingCastle != 0
	bQueenSide := (b.Pieces[King]&b.Colors[Black])&bQueenCastle != 0
	bKingSide := (b.Pieces[King]&b.Colors[Black])&bKingCastle != 0

	return (wKingSide && bQueenSide) || (wQueenSide && bKingSide)
}
