package client_test

import (
	"context"
	"strings"
	"testing"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/tools/datagen/client"
	"github.com/paulsonkoly/chess-3/tools/datagen/sampling"
	"github.com/paulsonkoly/chess-3/tools/datagen/shim"
	"github.com/paulsonkoly/chess-3/transp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var noSampling = sampling.NewCombined()

func newGameGen(config client.ClientConfig, ds sampling.Combined) *client.GameGen {
	s := search.New(1 * transp.MegaBytes)
	return client.NewGameGen(s, &config, nil, ds)
}

// newOpeningBoard generates a deterministic opening position to start a game
// from, so the tests don't always play out from startpos.
func newOpeningBoard(seed uint64, depth int) *board.Board {
	og := newOpeningGen(seed, depth, -1, 0)
	return og.Opening(context.Background())
}

// mustBoard parses a FEN into a fresh board.
func mustBoard(t *testing.T, fen string) *board.Board {
	t.Helper()
	b, err := board.FromFEN(fen)
	require.NoError(t, err)
	return b
}

// wdlOfWinner is the WDL of a game won by c, from White's perspective.
func wdlOfWinner(c chess.Color) shim.WDL {
	if c == chess.White {
		return shim.WhiteWins
	}
	return shim.BlackWins
}

// wdlFromScore derives the WDL a position implies on its own: the search score
// is from the side to move's perspective, the WDL is from White's.
func wdlFromScore(t *testing.T, fen string, score chess.Score, winMargin int) shim.WDL {
	t.Helper()

	fields := strings.Fields(fen)
	require.Len(t, fields, 6)

	var stm chess.Color
	switch fields[1] {
	case "w":
		stm = chess.White
	case "b":
		stm = chess.Black
	default:
		t.Fatalf("invalid side to move %q in FEN %s", fields[1], fen)
	}

	margin := chess.Score(winMargin)
	switch {
	case score > margin:
		return wdlOfWinner(stm)
	case score < -margin:
		return wdlOfWinner(stm.Flip())
	default:
		return shim.Draw
	}
}

// assertGameChain replays the positions of a game and asserts:
//
//   - the first position is the board the game was started from
//   - every position is legal
//   - every best move except possibly the last is legal in its position
//   - consecutive FENs follow from playing the previous best move
//   - a best move of 0 means the game ended on the board: checkmate when the
//     side to move is in check, otherwise a draw by stalemate, threefold
//     repetition or the fifty move rule (the search returns a null move for
//     rule draws even when legal moves exist); it is only allowed on the last
//     position. An adjudicated game ends with a playable best move that was
//     never played
//
// Game consumes the board it is given, so the starting board must be passed as
// its FEN captured before the game.
func assertGameChain(t *testing.T, startFEN string, positions []shim.Position) {
	t.Helper()

	require.NotEmpty(t, positions, "a game must produce at least one position")
	assert.Equal(
		t,
		client.RemoveFifty(t, startFEN),
		client.RemoveFifty(t, positions[0].FEN),
		"first position must be the starting board",
	)

	b, err := board.FromFEN(startFEN)
	require.NoError(t, err)

	for i, p := range positions {
		require.NoError(t, b.Valid(), "position %d is not valid", i)

		if i == len(positions)-1 {
			if p.BM == 0 {
				if b.InCheck(b.STM) {
					assert.Zero(t, legalMoveCount(b), "mate must have no legal moves")
					want := wdlOfWinner(b.STM.Flip())
					assert.Equal(t, want, p.WDL, "terminal WDL must match the mate result")
				} else {
					assert.Equal(t, shim.Draw, p.WDL, "terminal WDL must be a draw")
					if legalMoveCount(b) > 0 {
						assert.True(t, b.Threefold() >= 3 || b.FiftyCnt >= 100,
							"bm == 0 with legal moves requires a rule draw")
					}
				}
			}
			break
		}

		require.NotZero(t, p.BM, "only the last position may have no best move")
		require.True(t, b.IsPseudoLegal(p.BM), "position %d best move is not pseudo legal", i)

		b.MakeMove(p.BM)
		require.False(t, b.InCheck(b.STM.Flip()),
			"position %d best move leaves the king in check", i)

		assert.Equal(
			t,
			client.RemoveFifty(t, b.FEN()),
			client.RemoveFifty(t, positions[i+1].FEN),
			"FEN chain broken after position %d",
			i,
		)
	}
}

// TestGamePlaysOutToResult plays a full game without adjudication. The game
// must run to a terminal position, every recorded position must chain legally,
// and every position carries the game's result.
func TestGamePlaysOutToResult(t *testing.T) {
	config := client.ClientConfig{
		SoftNodes: 2_000,
		HardNodes: 8_000_000,
		// Draw and Win adjudication disabled: the game must play out to a
		// mate or rule draw
	}
	gg := newGameGen(config, noSampling)
	start := newOpeningBoard(7, 8)
	startFEN := start.FEN()

	positions := gg.Game(t.Context(), start)

	assertGameChain(t, startFEN, positions)

	// a finished game has a single result: every position carries the same WDL
	for i, p := range positions[1:] {
		assert.Equal(t, positions[0].WDL, p.WDL, "position %d has a different WDL", i+1)
	}
}

// TestGameDrawAdjudication: a draw margin that every evaluation falls into and
// DrawAfter == 0 must end the game after exactly DrawCount positions.
func TestGameDrawAdjudication(t *testing.T) {
	config := client.ClientConfig{
		SoftNodes:  2_000,
		HardNodes:  8_000_000,
		Draw:       true,
		DrawAfter:  0,
		DrawMargin: 10_000, // chess.Inf, every score is within the margin
		DrawCount:  3,
	}
	gg := newGameGen(config, noSampling)
	start := newOpeningBoard(7, 8)
	startFEN := start.FEN()

	positions := gg.Game(t.Context(), start)

	assert.Len(t, positions, config.DrawCount)
	// the last best move was recorded but never played
	assert.NotZero(t, positions[len(positions)-1].BM)
	assertGameChain(t, startFEN, positions)

	for i, p := range positions {
		assert.Equal(t, shim.Draw, p.WDL, "position %d must be annotated as a draw", i)
		assert.Equal(t, shim.Draw, wdlFromScore(t, p.FEN, p.Score, config.DrawMargin),
			"position %d score does not support a draw result", i)
	}
}

// TestGameBinIx plays a full-material game and asserts every position's BinIx
// equals the discretiser pipeline's output for that position's own board and
// WDL, computed independently from the recorded FEN chain.
func TestGameBinIx(t *testing.T) {
	ds := sampling.NewCombined(sampling.Phase{}, sampling.Outcome{})
	config := client.ClientConfig{
		SoftNodes: 2_000,
		HardNodes: 8_000_000,
	}
	start := newOpeningBoard(7, 8)
	startFEN := start.FEN()

	positions := newGameGen(config, ds).Game(t.Context(), mustBoard(t, startFEN))

	require.NotEmpty(t, positions)
	for i, p := range positions {
		b := mustBoard(t, p.FEN)
		want := ds.Value(sampling.BWDL{B: b, WDL: p.WDL})

		assert.Equal(t, want, p.BinIx, "position %d bin index", i)
		assert.GreaterOrEqual(t, p.BinIx, 0)
		assert.Less(t, p.BinIx, ds.Dim())
	}
}

// TestGameCancel pins the cancellation contract: a cancelled context makes
// Game return nil (a half finished game must not be emitted or labelled).
func TestGameCancel(t *testing.T) {
	config := client.ClientConfig{
		SoftNodes: 2_000,
		HardNodes: 8_000_000,
		WinCount:  4,
	}
	start := newOpeningBoard(7, 8)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	assert.Nil(t, newGameGen(config, noSampling).Game(ctx, start))
}

// TestGameDeterministic asserts the game is a pure function of the starting
// position and the configuration: identical inputs must replay the identical
// game. This matters for debugging datagen runs.
func TestGameDeterministic(t *testing.T) {
	config := client.ClientConfig{
		SoftNodes: 2_000,
		HardNodes: 8_000_000,
	}

	// two independent boards from the same seeded opening: identical starting
	// positions without copying boards
	a := newGameGen(config, noSampling).Game(t.Context(), newOpeningBoard(7, 8))
	b := newGameGen(config, noSampling).Game(t.Context(), newOpeningBoard(7, 8))

	require.NotEmpty(t, a)
	assert.Equal(t, a, b)
}
