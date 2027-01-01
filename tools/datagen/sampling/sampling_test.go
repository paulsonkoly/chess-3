package sampling_test

import (
	"testing"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/tools/datagen/sampling"
	"github.com/paulsonkoly/chess-3/tools/datagen/shim"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustBoard(t *testing.T, fen string) *board.Board {
	t.Helper()
	b, err := board.FromFEN(fen)
	require.NoError(t, err)
	return b
}

func materialFEN(m int) string {
	squares := make([]byte, 64)
	squares[0] = 'k'
	squares[63] = 'K'
	next := 1

	place := func(piece byte, n int) {
		for range n {
			for squares[next] != 0 {
				next++
			}
			squares[next] = piece
			next++
		}
	}

	side := func(m int, queen, rook, knight, bishop, pawn byte) {
		if m >= 9 {
			place(queen, 1)
			m -= 9
		}
		rooks := min(2, m/5)
		place(rook, rooks)
		m -= rooks * 5
		minor := min(4, m/3)
		knights := min(2, minor)
		place(knight, knights)
		place(bishop, minor-knights)
		m -= minor * 3
		place(pawn, m)
	}

	white := min(m, 39)
	side(white, 'Q', 'R', 'N', 'B', 'P')
	side(m-white, 'q', 'r', 'n', 'b', 'p')

	fen := make([]byte, 0, 80)
	empty := 0
	for rank := range 8 {
		for file := range 8 {
			c := squares[rank*8+file]
			if c == 0 {
				empty++
				continue
			}
			if empty > 0 {
				fen = append(fen, byte('0'+empty))
				empty = 0
			}
			fen = append(fen, c)
		}
		if empty > 0 {
			fen = append(fen, byte('0'+empty))
			empty = 0
		}
		if rank < 7 {
			fen = append(fen, '/')
		}
	}
	fen = append(fen, " w - - 0 1"...)
	return string(fen)
}

func TestPhase(t *testing.T) {
	phase := sampling.Phase{}
	assert.Equal(t, 13, phase.Dim())

	for m := range 79 {
		want := 0
		switch {
		case m >= 73:
			want = 12
		case m > 6:
			want = 1 + (m-7)/6
		}
		b := mustBoard(t, materialFEN(m))
		assert.Equal(t, want, phase.Value(sampling.BWDL{B: b}), "material %d", m)
	}
}

func TestOutcome(t *testing.T) {
	o := sampling.Outcome{}
	assert.Equal(t, 3, o.Dim())

	assert.Equal(t, 0, o.Value(sampling.BWDL{WDL: shim.Draw}))
	assert.Equal(t, 1, o.Value(sampling.BWDL{WDL: shim.WhiteWins}))
	assert.Equal(t, 2, o.Value(sampling.BWDL{WDL: shim.BlackWins}))
}

func TestImbalance(t *testing.T) {
	imb := sampling.Imbalance{}
	assert.Equal(t, 2, imb.Dim())

	for _, tt := range []struct {
		fen  string
		want int
	}{
		{"k7/8/8/8/8/8/8/K7 w - - 0 1", 0},
		{"k7/n7/8/8/8/8/N7/K7 w - - 0 1", 0},
		{"k7/r7/8/8/8/8/P7/K7 w - - 0 1", 1},
		{"k7/QQ6/8/8/8/8/8/K7 w - - 0 1", 1},
	} {
		assert.Equal(t, tt.want, imb.Value(sampling.BWDL{B: mustBoard(t, tt.fen)}), tt.fen)
	}
}
