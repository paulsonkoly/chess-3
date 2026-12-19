package chess

const StartPosFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

type Depth int8

const MaxPlies = 64

type Side byte

const (
	Short = Side(iota)
	Long
)

// Castles is bitmap encoding of possible castlings.
type Castles byte

const (
	ShortWhite = Castles(1 << (2*int(White) + int(Short)))
	LongWhite  = Castles(1 << (2*int(White) + int(Long)))
	ShortBlack = Castles(1 << (2*int(Black) + int(Short)))
	LongBlack  = Castles(1 << (2*int(Black) + int(Long)))
)

func Castle(c Color, s Side) Castles { return 1 << (2*int(c) + int(s)) }

type Color byte

const (
	White = Color(iota)
	Black

	Colors
)

func (c Color) Flip() Color { return c ^ 1 }

type Piece byte

const (
	NoPiece = Piece(iota)
	Pawn
	Knight
	Bishop
	Rook
	Queen
	King

	Pieces
)

func (p Piece) String() string {
	if p == NoPiece {
		return ""
	}
	return string(" pnbrqk"[p])
}
