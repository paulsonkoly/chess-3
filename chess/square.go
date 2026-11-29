package chess

import "fmt"

type Square int8

const (
	A1 = Square(iota)
	B1
	C1
	D1
	E1
	F1
	G1
	H1
	A2
	B2
	C2
	D2
	E2
	F2
	G2
	H2
	A3
	B3
	C3
	D3
	E3
	F3
	G3
	H3
	A4
	B4
	C4
	D4
	E4
	F4
	G4
	H4
	A5
	B5
	C5
	D5
	E5
	F5
	G5
	H5
	A6
	B6
	C6
	D6
	E6
	F6
	G6
	H6
	A7
	B7
	C7
	D7
	E7
	F7
	G7
	H7
	A8
	B8
	C8
	D8
	E8
	F8
	G8
	H8

	Squares
)

type Coord int8

const (
	FirstRank Coord = iota
	SecondRank
	ThirdRank
	FourthRank
	FifthRank
	SixthRank
	SeventhRank
	EighthRank
)

const (
	AFile Coord = iota
	BFile
	CFile
	DFile
	EFile
	FFile
	GFile
	HFile
)

const (
	FileMask = Square(7)
	RankMask = Square(7 << 3)
)

func SquareAt(file Coord, rank Coord) Square {
	return Square(rank*8)&RankMask + Square(file)&FileMask
}

func Chebyshev(a, b Square) int {
	ax, ay, bx, by := int(a%8), int(a/8), int(b%8), int(b/8)
	return max(Abs(ax-bx), Abs(ay-by))
}

func (s Square) String() string {
	return fmt.Sprintf("%c%c", s%8+'a', s/8+'1')
}

func (s Square) File() Coord {
	return Coord(s & 7)
}

func (s Square) Rank() Coord {
	return Coord((s >> 3) & 7)
}

// Parity is 0 for dark squares 1 for light squares.
func (s Square) Parity() Coord {
	return (s.File() ^ s.Rank()) & 1
}

// BB is the bitboard with a single bit set at s.
func (s Square) BB() BitBoard {
	return BitBoard(1) << s
}

// FromPerspectiveOf flips a rank of s to be from c's perspective. For white
// it's untouched, for black 0 maps to 7 and 7 maps to 0.
func (r Coord) FromPerspectiveOf(c Color) Coord {
	return r ^ Coord(c)*7
}
