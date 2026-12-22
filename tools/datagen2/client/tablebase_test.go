package client_test

import (
	"testing"

	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/tools/datagen2/client"
	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTablebase(t *testing.T) *client.Tablebase {
	t.Helper()
	tb, err := client.NewTablebase("testdata/tb")
	require.NoError(t, err)
	t.Cleanup(tb.Close)
	return tb
}

// TestTablebaseLookup probes known 3-man results. The fixtures only contain
// KQvK, KRvK and KPvK tables: KQ and KR always win for the side with the
// piece, KPvK is drawn with the defender holding the rook pawn corner.
func TestTablebaseLookup(t *testing.T) {
	tb := newTablebase(t)

	for _, tt := range []struct {
		fen  string
		want shim.WDL
	}{
		// white has the queen: white wins regardless of the side to move
		{"4k3/8/8/8/8/8/8/4K2Q w - - 0 1", shim.WhiteWins},
		{"4k3/8/8/8/8/8/8/4K2Q b - - 0 1", shim.WhiteWins},
		// black has the queen: black wins regardless of the side to move
		{"4k2q/8/8/8/8/8/8/4K3 w - - 0 1", shim.BlackWins},
		{"4k2q/8/8/8/8/8/8/4K3 b - - 0 1", shim.BlackWins},
		// the defender holds the h pawn corner: draw
		{"7k/7P/8/8/8/8/8/K7 w - - 0 1", shim.Draw},
		{"7k/7P/8/8/8/8/8/K7 b - - 0 1", shim.Draw},
	} {
		wdl, err := tb.Lookup(mustBoard(t, tt.fen))
		require.NoError(t, err, tt.fen)
		assert.Equal(t, tt.want, wdl, tt.fen)
	}
}

// TestTablebaseLookupMiss asserts the structural miss cases: too many pieces,
// castling rights on a position that would otherwise hit, and an unparseable
// FEN.
func TestTablebaseLookupMiss(t *testing.T) {
	tb := newTablebase(t)

	for _, fen := range []string{
		chess.StartPosFEN,                // 32 men
		"4k2r/8/8/8/8/8/8/4K3 w k - 0 1", // KRvK material, castling right
		"8/8/8/8/8/8/8/8 w - - 0 1",      // no kings
	} {
		_, err := tb.Lookup(mustBoard(t, fen))
		assert.ErrorIs(t, err, client.ErrNoTBHit, fen)
	}
}
