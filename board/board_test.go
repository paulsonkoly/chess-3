package board_test

import (
	"testing"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/move"

	. "github.com/paulsonkoly/chess-3/chess"
	"github.com/stretchr/testify/assert"
)

func TestCastle(t *testing.T) {
	b := Must(board.FromFEN("k7/p7/8/8/8/8/8/R3K2R w KQ - 0 1"))
	m := move.From(E1) | move.To(G1)

	r := b.MakeMove(m)

	assert.Equal(t, Castles(0), b.Castles)
	assert.Equal(t, NoPiece, b.SquaresToPiece[E1])
	assert.Equal(t, Rook, b.SquaresToPiece[F1])
	assert.Equal(t, King, b.SquaresToPiece[G1])
	assert.Equal(t, NoPiece, b.SquaresToPiece[H1])

	b.UndoMove(m, r)

	assert.Equal(t, ShortWhite|LongWhite, b.Castles)
	assert.Equal(t, King, b.SquaresToPiece[E1])
	assert.Equal(t, NoPiece, b.SquaresToPiece[F1])
	assert.Equal(t, NoPiece, b.SquaresToPiece[G1])
	assert.Equal(t, Rook, b.SquaresToPiece[H1])

	m = move.From(E1) | move.To(F1)

	r = b.MakeMove(m)

	assert.Equal(t, Castles(0), b.Castles)

	b.UndoMove(m, r)

	assert.Equal(t, ShortWhite|LongWhite, b.Castles)

	m = move.From(A1) | move.To(B1)

	r = b.MakeMove(m)

	assert.Equal(t, ShortWhite, b.Castles)

	b.UndoMove(m, r)

	assert.Equal(t, ShortWhite|LongWhite, b.Castles)
}

func TestMoveCounts(t *testing.T) {
	b := Must(board.FromFEN("6k1/1n3ppp/4r3/8/8/3B3P/2R2PP1/6K1 w - - 10 111"))

	r1 := b.MakeMove(move.From(C2) | move.To(C7))
	assert.Equal(t, "6k1/1nR2ppp/4r3/8/8/3B3P/5PP1/6K1 b - - 11 111", b.FEN())
	// black move increments full move counter
	r2 := b.MakeMove(move.From(B7) | move.To(D6))
	assert.Equal(t, "6k1/2R2ppp/3nr3/8/8/3B3P/5PP1/6K1 w - - 12 112", b.FEN())
	// pawn move resets fifty move counter
	r3 := b.MakeMove(move.From(G2) | move.To(G3))
	assert.Equal(t, "6k1/2R2ppp/3nr3/8/8/3B2PP/5P2/6K1 b - - 0 112", b.FEN())

	b.UndoMove(move.From(G2)|move.To(G3), r3)
	assert.Equal(t, "6k1/2R2ppp/3nr3/8/8/3B3P/5PP1/6K1 w - - 12 112", b.FEN())
	b.UndoMove(move.From(B7)|move.To(D6), r2)
	assert.Equal(t, "6k1/1nR2ppp/4r3/8/8/3B3P/5PP1/6K1 b - - 11 111", b.FEN())
	b.UndoMove(move.From(C2)|move.To(C7), r1)
	assert.Equal(t, "6k1/1n3ppp/4r3/8/8/3B3P/2R2PP1/6K1 w - - 10 111", b.FEN())
}

func TestThreefold(t *testing.T) {
	tests := []struct {
		name  string
		fen   string
		moves []move.Move
		want  Depth
	}{
		{"fresh fen has no repetition", StartPosFEN, nil, 1},
		{"repetition of position 3x gives 3", StartPosFEN, []move.Move{
			move.From(G1) | move.To(F3), move.From(G8) | move.To(F6),
			move.From(F3) | move.To(G1), move.From(F6) | move.To(G8),
			move.From(G1) | move.To(F3), move.From(G8) | move.To(F6),
			move.From(F3) | move.To(G1), move.From(F6) | move.To(G8),
		}, 3},
		{"repetition of position with gap", StartPosFEN, []move.Move{
			move.From(G1) | move.To(F3), move.From(G8) | move.To(F6),
			move.From(F3) | move.To(E5), move.From(F6) | move.To(D5),
			move.From(E5) | move.To(F3), move.From(D5) | move.To(F6),
			move.From(F3) | move.To(G1), move.From(F6) | move.To(G8),
			move.From(G1) | move.To(F3), move.From(G8) | move.To(F6),
			move.From(F3) | move.To(E5), move.From(F6) | move.To(D5),
			move.From(E5) | move.To(F3), move.From(D5) | move.To(F6),
			move.From(F3) | move.To(G1), move.From(F6) | move.To(G8),
		}, 3},
		{"different castling right does not count as same position",
			"4k3/8/8/8/8/8/8/R3K2R w KQ - 0 1", []move.Move{
				move.From(A1) | move.To(B1), move.From(E8) | move.To(D8),
				move.From(B1) | move.To(A1), move.From(D8) | move.To(E8),
				move.From(A1) | move.To(B1), move.From(E8) | move.To(D8),
				move.From(B1) | move.To(A1), move.From(D8) | move.To(E8),
			}, 2},
		{"different en passant does not count as same position",
			"4k3/8/8/1Pp5/8/8/8/4K3 w - a6 0 1", []move.Move{
				move.From(E1) | move.To(D1), move.From(E8) | move.To(D8),
				move.From(D1) | move.To(E1), move.From(D8) | move.To(E8),
				move.From(E1) | move.To(D1), move.From(E8) | move.To(D8),
				move.From(D1) | move.To(E1), move.From(D8) | move.To(E8),
			}, 2},
		{"same colour and type pieces swapping places is the same position",
			"4k3/8/2n1n3/8/8/2N1N3/8/4K3 w - - 0 1", []move.Move{
				move.From(C3) | move.To(D5), move.From(C6) | move.To(D8),
				move.From(E3) | move.To(D1), move.From(E6) | move.To(D4),
				move.From(D5) | move.To(E3), move.From(D8) | move.To(E6),
				move.From(D1) | move.To(C3), move.From(D4) | move.To(C6),
				move.From(C3) | move.To(D5), move.From(C6) | move.To(D8),
				move.From(E3) | move.To(D1), move.From(E6) | move.To(D4),
				move.From(D5) | move.To(E3), move.From(D8) | move.To(E6),
				move.From(D1) | move.To(C3), move.From(D4) | move.To(C6),
			}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := Must(board.FromFEN(tt.fen))

			for _, m := range tt.moves {
				b.MakeMove(m)
			}

			assert.Equal(t, tt.want, b.Threefold(), "fen %s", tt.fen)
		})
	}
}
