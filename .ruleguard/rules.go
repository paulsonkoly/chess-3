package gorules

import "github.com/quasilyte/go-ruleguard/dsl"

const chessPkg = "github.com/paulsonkoly/chess-3/chess"

//doc:summary prefers chess helper methods over manual coordinate and bitboard arithmetic
func chessHelpers(m dsl.Matcher) {
	m.Import(chessPkg)

	m.Match(`$s / 8`).
		Where(m.File().Imports(chessPkg) && m["s"].Type.Is("chess.Square")).
		Report(`use $s.Rank()`)

	m.Match(`$s % 8`).
		Where(m.File().Imports(chessPkg) && m["s"].Type.Is("chess.Square")).
		Report(`use $s.File()`)

	m.Match(`1 << $s`, `BitBoard(1) << $s`, `chess.BitBoard(1) << $s`).
		Where(m.File().Imports(chessPkg) && m["s"].Type.Is("chess.Square")).
		Report(`use $s.BB()`)

	m.Match(`($r << 3) + $f`, `$r * 8 + $f`, `$r << 3 | $f`, `$r * 8 | $f`).
		Where(
			m.File().Imports(chessPkg) &&
				((m["r"].Type.Is("chess.Coord") && m["f"].Type.Is("chess.Coord")) ||
					(m["r"].Type.Is("chess.Square") && m["f"].Type.Is("chess.Square")))).
		Report(`declare $f and $r as Coord and use SquareAt($f, $r)`)

	m.Match(`Square(($r << 3) + $f)`, `Square($r * 8 + $f)`, `Square($r << 3 | $f)`, `Square($r * 8 | $f)`).
		Where(
			m.File().Imports(chessPkg) &&
				(!m["r"].Type.Is("chess.Coord") || !m["f"].Type.Is("chess.Coord")) &&
				(!m["r"].Type.Is("chess.Square") || !m["f"].Type.Is("chess.Square"))).
		Report(`declare $f and $r as Coord and use SquareAt($f, $r)`)

	m.Match(`$c ^ 1`).
		Where(m.File().Imports(chessPkg) && m["c"].Type.Is("chess.Color")).
		Report(`use $c.Flip()`)

	m.Match(`for $c := White; $c <= Black; $c++ { $*_ }`).
		Where(m.File().Imports(chessPkg) && m["c"].Type.Is("chess.Color")).
		Report(`use range Colors`)

	m.Match(`for $p := NoPiece; $p <= King; $p++ { $*_ }`).
		Where(m.File().Imports(chessPkg) && m["p"].Type.Is("chess.Piece")).
		Report(`use range Pieces`)
}
