package attacks_test

import (
	"testing"

	"github.com/paulsonkoly/chess-3/attacks"
	"github.com/stretchr/testify/assert"

	. "github.com/paulsonkoly/chess-3/chess"
)

func squaresOf(t *testing.T, bb BitBoard) []Square {
	t.Helper()

	sqrs := make([]Square, 0, 10)
	for ; bb != 0; bb &= bb - 1 {
		sq := bb.LowestSet()
		sqrs = append(sqrs, sq)
	}
	return sqrs
}

func TestKingMoves(t *testing.T) {
	want := []Square{D3, E3, F3, D4, F4, D5, E5, F5}
	got := squaresOf(t, attacks.KingMoves(E4))

	assert.ElementsMatch(t, want, got)
}

func TestKnightMoves(t *testing.T) {
	want := []Square{B4, C5, E5, F4, F2, E1, C1, B2}
	got := squaresOf(t, attacks.KnightMoves(D3))

	assert.ElementsMatch(t, want, got)
}

func TestBishopMoves(t *testing.T) {
	want := []Square{A1, B2, D4, E5, F6, G7, H8, D2, E1, B4, A5}
	got := squaresOf(t, attacks.BishopMoves(C3, 0))

	assert.ElementsMatch(t, want, got)
}

func TestRookMoves(t *testing.T) {
	want := []Square{E1, E2, E3, E4, E6, E7, E8, A5, B5, C5, D5, F5, G5, H5}
	got := squaresOf(t, attacks.RookMoves(E5, 0))

	assert.ElementsMatch(t, want, got)
}

func TestPawnSinglePushMoves(t *testing.T) {
	tests := []struct {
		name  string
		from  BitBoard
		color Color
		to    BitBoard
	}{
		{
			name:  "pawn push white",
			from:  BitBoardFromSquares(B1, E5, D7, C8, G8),
			color: White,
			to:    BitBoardFromSquares(B2, E6, D8),
		},
		{
			name:  "pawn push black",
			from:  BitBoardFromSquares(B1, E5, D7, C8, G8),
			color: Black,
			to:    BitBoardFromSquares(E4, D6, C7, G7),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.to, attacks.PawnSinglePushMoves(tt.from, tt.color))
		})
	}

}

func TestPawnCaptureMoves(t *testing.T) {
	tests := []struct {
		name  string
		from  BitBoard
		color Color
		to    BitBoard
	}{
		{
			name:  "pawn capture white",
			from:  BitBoardFromSquares(B1, E5, D7, G8),
			color: White,
			to:    BitBoardFromSquares(A2, C2, D6, F6, C8, E8),
		},
		{
			name:  "pawn capture black",
			from:  BitBoardFromSquares(B1, E5, D7, G8),
			color: Black,
			to:    BitBoardFromSquares(D4, F4, C6, E6, F7, H7),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.to, attacks.PawnCaptureMoves(tt.from, tt.color))
		})
	}
}
