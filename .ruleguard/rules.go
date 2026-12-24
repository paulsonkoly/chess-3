package gorules

import "github.com/quasilyte/go-ruleguard/dsl"

const chessPkg = "github.com/paulsonkoly/chess-3/chess"
const evalPkg = `^github\.com/paulsonkoly/chess-3/eval$`
const boardPkg = "github.com/paulsonkoly/chess-3/board"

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

	m.Match(`$b != 0 && $b&($b-1) == 0`, `$b&($b-1) == 0 && $b != 0`).
		Where(m.File().Imports(chessPkg) && m["b"].Type.Is("chess.BitBoard")).
		Report(`use $b.One()`)
}

//doc:summary prefers named chess constants over numeric eval indexes
func evalIndexConstants(m dsl.Matcher) {
	m.Match(`$e.sp[$c][$p]`).
		Where(
			m.File().PkgPath.Matches(evalPkg) &&
				(m["c"].Text.Matches(`^[0-9]+$`) || m["p"].Text.Matches(`^[0-9]+$`))).
		Report(`use named Color/Phase constants for sp indexes`)

	m.Match(`$e.attacks[$c][$p]`).
		Where(
			m.File().PkgPath.Matches(evalPkg) &&
				(m["c"].Text.Matches(`^[0-9]+$`) || m["p"].Text.Matches(`^[0-9]+$`))).
		Report(`use named Color/Piece constants for attacks indexes`)
}

//doc:summary prefers named chess constants for board field indexes
func boardIndexConstants(m dsl.Matcher) {
	m.Import(boardPkg)

	m.Match(`$b.Colors[$c]`).
		Where(
			(m["b"].Type.Is("board.Board") || m["b"].Type.Is("*board.Board")) &&
				m["c"].Text.Matches(`^[0-9]+$`)).
		Report(`use White/Black for Colors indexes`)

	m.Match(`$b.Pieces[$p]`).
		Where(
			(m["b"].Type.Is("board.Board") || m["b"].Type.Is("*board.Board")) &&
				m["p"].Text.Matches(`^[0-9]+$`)).
		Report(`use a Piece constant for Pieces indexes`)

	m.Match(`$b.SquaresToPiece[$s]`).
		Where(
			(m["b"].Type.Is("board.Board") || m["b"].Type.Is("*board.Board")) &&
				m["s"].Text.Matches(`^[0-9]+$`)).
		Report(`use a Square constant or SquareAt(...) for SquaresToPiece indexes`)

	m.Match(`$b.Counts[$c][$p]`).
		Where(
			(m["b"].Type.Is("board.Board") || m["b"].Type.Is("*board.Board")) &&
				(m["c"].Text.Matches(`^[0-9]+$`) || m["p"].Text.Matches(`^[0-9]+$`))).
		Report(`use Color/Piece constants for Counts indexes`)
}
