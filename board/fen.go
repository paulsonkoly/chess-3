package board

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	. "github.com/paulsonkoly/chess-3/chess"
)

// FromFEN creates a new board from a FEN string. It returns error in case the FEN string is invalid.
func FromFEN(fen string) (*Board, error) {
	b := Board{}

	if err := ParseFEN(&b, []byte(fen)); err != nil {
		return nil, err
	}

	b.ResetHashes()

	return &b, nil
}

// ParseFEN is a no allocation version of FEN parsing. It fills in the board in
// *b and it omits allocating the board hash. It returns error in case the FEN
// string is invalid.
//
// Note, that moves cannot be executed on the board without a hash, and search
// on such board does not work.
func ParseFEN(b *Board, fen []byte) error {
	p := fenParser{fen: fen, l: len(fen), b: b}

	*b = Board{}

	if err := p.seq(
		p.position,
		p.stm,
		p.cRights,
		p.enPassant,
		p.fifty,
		p.fullMoves,
	); err != nil {
		return err
	}

	return nil
}

var cToP = map[byte]Piece{
	'p': Pawn, 'r': Rook, 'n': Knight, 'b': Bishop, 'q': Queen, 'k': King,
	'P': Pawn, 'R': Rook, 'N': Knight, 'B': Bishop, 'Q': Queen, 'K': King,
}

type fenParser struct {
	fen []byte
	ix  int
	l   int
	b   *Board
}

func (fp *fenParser) seq(parsers ...func() error) error {
	first := true
	for _, parser := range parsers {

		if first {
			first = false
		} else {
			for fp.ix < fp.l && fp.fen[fp.ix] == ' ' {
				fp.ix++
			}

			if fp.ix >= fp.l {
				return errors.New("premature end of fen")
			}
		}

		if err := parser(); err != nil {
			return err
		}
	}
	return nil
}

func (fp *fenParser) position() error {
	rank := 7
	file := 0

	for fp.ix < fp.l {
		sq := (8 * rank) + file
		c := fp.fen[fp.ix]

		switch c {

		case '1', '2', '3', '4', '5', '6', '7', '8':
			file += int(c - '0')
			if file > 8 {
				return errors.New("invalid position")
			}

		case '/':
			file = 0
			rank--
			if rank < 0 {
				return errors.New("invalid position")
			}

		case 'p', 'r', 'n', 'b', 'q', 'k', 'P', 'R', 'N', 'B', 'Q', 'K':

			if sq < 0 || sq > 63 {
				return errors.New("invalid position")
			}
			bb := BitBoard(1 << sq)

			color := White
			piece := cToP[c]
			if c > 'a' && c < 'z' {
				color = Black
			}
			fp.b.Pieces[piece] |= bb
			fp.b.Colors[color] |= bb
			fp.b.SquaresToPiece[sq] = piece
			fp.b.Counts[color][piece]++
			file++
			if file > 8 {
				return errors.New("invalid position")
			}

		case ' ':
			return nil

		default:
			return fmt.Errorf("invalid char %c", c)
		}

		fp.ix++
	}

	fp.ix++
	return nil
}

func (fp *fenParser) stm() error {
	switch fp.fen[fp.ix] {
	case 'w':
		fp.b.STM = White
	case 'b':
		fp.b.STM = Black
	default:
		return fmt.Errorf("w or b expected, got %c", fp.fen[fp.ix])
	}
	fp.ix++

	return nil
}

func (fp *fenParser) cRights() error {
	for fp.ix < fp.l && fp.fen[fp.ix] != ' ' {
		switch fp.fen[fp.ix] {
		case 'K':
			fp.b.Castles |= ShortWhite
		case 'Q':
			fp.b.Castles |= LongWhite
		case 'k':
			fp.b.Castles |= ShortBlack
		case 'q':
			fp.b.Castles |= LongBlack
		case '-':

		default:
			return fmt.Errorf("expecting K, Q, k, q or - got %c", fp.fen[fp.ix])
		}

		fp.ix++
	}
	return nil
}

func (fp *fenParser) enPassant() error {
	if fp.fen[fp.ix] != '-' {
		if fp.ix+1 >= fp.l {
			return errors.New("premature end of fen")
		}
		if fp.fen[fp.ix] < 'a' || fp.fen[fp.ix] > 'h' || fp.fen[fp.ix+1] < '1' || fp.fen[fp.ix+1] > '8' {
			return fmt.Errorf("square expected got %c%c", fp.fen[fp.ix], fp.fen[fp.ix+1])
		}
		file := Coord(fp.fen[fp.ix] - 'a')
		rank := Coord(fp.fen[fp.ix+1] - '1')
		fp.b.EnPassant = SquareAt(file, rank)
		fp.ix++
	}
	fp.ix++
	return nil
}

func (fp *fenParser) fifty() error {
	cnt, err := fp.counter()
	if err != nil {
		return err
	}

	if cnt < 0 || cnt > 100 {
		return fmt.Errorf("fifty move count out of range %d", cnt)
	}

	fp.b.FiftyCnt = Depth(cnt)
	return nil
}

func (fp *fenParser) fullMoves() error {
	cnt, err := fp.counter()
	if err != nil {
		return err
	}

	if cnt < 1 {
		return fmt.Errorf("full move count out of range %d", cnt)
	}

	fp.b.fullMoves = cnt
	return nil
}

func (fp *fenParser) counter() (int, error) {
	cnt := 0
	for fp.ix < fp.l && fp.fen[fp.ix] != ' ' {
		if fp.fen[fp.ix] < '0' || fp.fen[fp.ix] > '9' {
			return 0, fmt.Errorf("digit expected got %c", fp.fen[fp.ix])
		}
		cnt *= 10
		cnt += int(fp.fen[fp.ix] - '0')
		fp.ix++
	}

	return cnt, nil
}

func (b Board) FEN() string {
	s := " PNBRQK pnbrqk"
	sb := strings.Builder{}

	count := 0

	for rank := Coord(7); rank >= 0; rank-- {
		for file := range Coord(8) {
			sq := SquareAt(file, rank)
			p := b.SquaresToPiece[sq]

			if p != NoPiece {
				c := Black

				if b.Colors[White]&sq.BB() != 0 {
					c = White
				}

				if count > 0 {
					sb.WriteString(strconv.Itoa(count))
					count = 0
				}

				sb.WriteByte(s[int(7*c)+int(p)])
			} else {
				count++
			}
		}
		if count > 0 {
			sb.WriteString(strconv.Itoa(count))
			count = 0
		}
		if rank != 0 {
			sb.WriteString("/")
		}
	}

	fmt.Fprintf(&sb, " %c ", "wb"[b.STM])

	if b.Castles&ShortWhite != 0 {
		sb.WriteString("K")
	}

	if b.Castles&LongWhite != 0 {
		sb.WriteString("Q")
	}

	if b.Castles&ShortBlack != 0 {
		sb.WriteString("k")
	}

	if b.Castles&LongBlack != 0 {
		sb.WriteString("q")
	}
	if b.Castles == 0 {
		sb.WriteString("-")
	}
	sb.WriteString(" ")

	if b.EnPassant == 0 {
		sb.WriteString("-")
	} else {
		sb.WriteString(b.EnPassant.String())
	}
	sb.WriteString(" ")
	fmt.Fprintf(&sb, "%d %d", b.FiftyCnt, b.fullMoves)

	return sb.String()
}
