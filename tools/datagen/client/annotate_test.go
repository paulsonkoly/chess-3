package client

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/paulsonkoly/chess-3/board"
	. "github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/move"
	"github.com/paulsonkoly/chess-3/tools/datagen/sampling"
	"github.com/paulsonkoly/chess-3/tools/datagen/shim"
)

// annotateFixture builds a GameGen with a fixed game from startFEN and moves,
// leaving the board on the final position so annotate can walk back through the
// recorded reversals.
func annotateFixture(
	t *testing.T,
	startFEN string,
	moves []move.Move,
	tb *Tablebase,
	ds []sampling.Discretiser,
) (*GameGen, *board.Board) {
	t.Helper()

	b := Must(board.FromFEN(startFEN))

	gg := &GameGen{tb: tb, ds: ds}
	for _, m := range moves {
		require.True(t, b.IsPseudoLegal(m), "move %s must be pseudo-legal", m)
		gg.positions = append(gg.positions, shim.Position{FEN: b.FEN(), BM: m})
		gg.recordedAt = append(gg.recordedAt, len(gg.reversals))

		rev := b.MakeMove(m)
		require.False(t, b.InCheck(b.STM.Flip()), "move %s leaves its king in check", m)
		gg.reversals = append(gg.reversals, reversal{bm: m, rev: rev})
	}
	gg.positions = append(gg.positions, shim.Position{FEN: b.FEN()})
	gg.recordedAt = append(gg.recordedAt, len(gg.reversals))

	return gg, b
}

func RemoveFifty(t *testing.T, fen string) string {
	t.Helper()
	parts := strings.Split(fen, " ")
	parts[4] = parts[5]
	parts = parts[:5]
	return strings.Join(parts, " ")
}

func TestAnnotateTBCorrection(t *testing.T) {
	tb, err := NewTablebase("testdata/tb")
	require.NoError(t, err)
	t.Cleanup(tb.Close)

	ds := []sampling.Discretiser{sampling.Phase{}}
	gg, b := annotateFixture(
		t,
		"4k3/8/8/8/8/8/8/R3K3 w - - 0 1",
		[]move.Move{
			move.From(A1) | move.To(A2),
			move.From(E8) | move.To(E7),
			move.From(A2) | move.To(A3),
			move.From(E7) | move.To(F6),
		},
		tb,
		ds,
	)

	fens := make([]string, len(gg.positions))
	for i, p := range gg.positions {
		fens[i] = p.FEN
	}

	gg.annotate(b, shim.Draw)

	for i, p := range gg.positions {
		// fens match minus fifty count
		assert.Equal(t, RemoveFifty(t, fens[i]), RemoveFifty(t, p.FEN), "position %d FEN must not change", i)
		pb := Must(board.FromFEN(p.FEN))

		assert.Zero(t, pb.FiftyCnt, "fifty count should be reset")

		verdict, err := tb.Lookup(pb)
		require.NoError(t, err, "position %d must be in the tablebase", i)
		require.NotEqual(t, shim.Draw, verdict, "tablebase verdict must contradict the game result")
		assert.Equal(t, verdict, p.WDL, "position %d WDL", i)
		assert.Equal(t, ds[0].Value(sampling.BWDL{B: pb, WDL: verdict}), p.Buckets[0], "position %d bucket", i)
	}
}

func TestAnnotateTBLookupMissKeepsResult(t *testing.T) {
	tb, err := NewTablebase("testdata/tb")
	require.NoError(t, err)
	t.Cleanup(tb.Close)

	ds := []sampling.Discretiser{sampling.Phase{}}
	gg, b := annotateFixture(
		t,
		StartPosFEN,
		[]move.Move{
			move.From(E2) | move.To(E4),
			move.From(E7) | move.To(E5),
		},
		tb,
		ds,
	)

	gg.annotate(b, shim.BlackWins)

	for i, p := range gg.positions {
		pb := Must(board.FromFEN(p.FEN))
		assert.Equal(t, shim.BlackWins, p.WDL, "position %d must keep the game result", i)
		assert.Equal(t, ds[0].Value(sampling.BWDL{B: pb, WDL: shim.BlackWins}), p.Buckets[0], "position %d bucket", i)
	}
}
