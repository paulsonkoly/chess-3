package eval

import (
	"github.com/paulsonkoly/chess-3/board"
	. "github.com/paulsonkoly/chess-3/chess"
)

// tuner:off

const PawnKingCacheSize = 16 * 1024

type PawnKingCache struct {
	hash  board.Hash
	accum [Colors][Phases]Score
}

// tuner:on

func (e *Eval[T]) addStormShelter(b *board.Board, c *CoeffSet[T]) {
	var accum [Colors][Phases]T

	// tuner:off
	// It is not possible to cache in the tuner as the coeffs are changing, thus
	// score always needs recomputing.
	var (
		t     T
		hash  board.Hash
	)
	if _, ok := any(t).(Score); ok {
		wKHash := board.PiecesRand[White][King][e.kings[White].sq]
		bKHash := board.PiecesRand[Black][King][e.kings[Black].sq]
		hash = b.Hashes().Pawn ^ wKHash ^ bKHash

		if e.pawnKingCache[hash%PawnKingCacheSize].hash == hash {
			entry := &e.pawnKingCache[hash%PawnKingCacheSize].accum
			e.kingAttacks[White][MG] += T(entry[White][MG])
			e.kingAttacks[White][EG] += T(entry[White][EG])
			e.kingAttacks[Black][MG] += T(entry[Black][MG])
			e.kingAttacks[Black][EG] += T(entry[Black][EG])
			return
		}
	}
	// tuner:on

	for color := range Colors {
		them := color.Flip()
		eKing := e.kings[them].sq
		kFile := eKing.File()
		kRank := eKing.Rank().FromPerspectiveOf(them)

		switch shelterIx, shelterKind := shelter(b, them); shelterKind {

		case invalidShelter:
			accum[color][MG] -= c.InvalidShelter[MG]
			accum[color][EG] -= c.InvalidShelter[EG]

		case smallShelter:
			accum[color][MG] -= c.SmallShelter[MG][shelterIx]
			accum[color][EG] -= c.SmallShelter[EG][shelterIx]

		case normalShelter:
			accum[color][MG] -= c.Shelter[MG][shelterIx]
			accum[color][EG] -= c.Shelter[EG][shelterIx]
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
					accum[color][MG] += c.KingStorm[MG][0][dist]
					accum[color][EG] += c.KingStorm[EG][0][dist]
				}
			}

			if theirPawns&fileBB == 0 {
				accum[color][MG] += c.KingOpenFile[MG][0]
				accum[color][EG] += c.KingOpenFile[EG][0]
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
					accum[color][MG] += c.KingStorm[MG][1][dist]
					accum[color][EG] += c.KingStorm[EG][1][dist]
				}
			}

			if theirPawns&fileBB == 0 {
				accum[color][MG] += c.KingOpenFile[MG][1]
				accum[color][EG] += c.KingOpenFile[EG][1]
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
					accum[color][MG] += c.KingStorm[MG][2][dist]
					accum[color][EG] += c.KingStorm[EG][2][dist]
				}
			}

			if theirPawns&fileBB == 0 {
				accum[color][MG] += c.KingOpenFile[MG][2]
				accum[color][EG] += c.KingOpenFile[EG][2]
			}
		}
	}

	e.kingAttacks[White][MG] += accum[White][MG]
	e.kingAttacks[White][EG] += accum[White][EG]
	e.kingAttacks[Black][MG] += accum[Black][MG]
	e.kingAttacks[Black][EG] += accum[Black][EG]

	// tuner:off
	if _, ok := any(t).(Score); ok {
		e.pawnKingCache[hash%PawnKingCacheSize].hash = hash
		e.pawnKingCache[hash%PawnKingCacheSize].accum[White][MG] = Score(accum[White][MG])
		e.pawnKingCache[hash%PawnKingCacheSize].accum[White][EG] = Score(accum[White][EG])
		e.pawnKingCache[hash%PawnKingCacheSize].accum[Black][MG] = Score(accum[Black][MG])
		e.pawnKingCache[hash%PawnKingCacheSize].accum[Black][EG] = Score(accum[Black][EG])
	}
	// tuner:on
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
