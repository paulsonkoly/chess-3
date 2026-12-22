package client_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/tools/datagen2/client"
	"github.com/paulsonkoly/chess-3/tools/datagen2/sampling"
	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
	"github.com/paulsonkoly/chess-3/transp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var noSampling = sampling.NewCombined()

func newGameGen(config client.ClientConfig, ds sampling.Combined) *client.GameGen {
	return newTBGameGen(config, nil, ds)
}

func newTBGameGen(config client.ClientConfig, tb *client.Tablebase, ds sampling.Combined) *client.GameGen {
	s := search.New(1 * transp.MegaBytes)
	return client.NewGameGen(s, &config, tb, ds)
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
	assert.Equal(t, startFEN, positions[0].FEN, "first position must be the starting board")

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

		assert.Equal(t, b.FEN(), positions[i+1].FEN, "FEN chain broken after position %d", i)
	}
}

// TestGamePlaysOutToResult plays a full game without adjudication. The game
// must run until the side to move has no legal moves, and every recorded
// position must chain legally.
func TestGamePlaysOutToResult(t *testing.T) {
	config := client.ClientConfig{
		SoftNodes: 2_000,
		HardNodes: 8_000_000,
		// Draw and Win adjudication disabled: the game must play out to a
		// mate or stalemate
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
	require.NotEqual(t, shim.Draw, positions[0].WDL,
		"expected the fixed-seed game to end in a decisive result")

	// weak fixed-seed play ends long before this; a runaway indicates the game
	// generator is shuffling without progress
	assert.Less(t, len(positions), 600, "game played too many moves")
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

// TestGameWinAdjudication: WinAfter == 0 with WinCount == 2 must end the game
// once the same side has been decisively ahead for two consecutive positions.
// The expected winner is derived from the recorded scores and side to move.
func TestGameWinAdjudication(t *testing.T) {
	config := client.ClientConfig{
		SoftNodes: 2_000,
		HardNodes: 8_000_000,
		Win:       true,
		WinAfter:  0,
		WinMargin: 1,
		WinCount:  2,
	}
	gg := newGameGen(config, noSampling)
	start := newOpeningBoard(7, 8)
	startFEN := start.FEN()

	positions := gg.Game(t.Context(), start)

	assert.Len(t, positions, config.WinCount)
	assert.NotZero(t, positions[len(positions)-1].BM)
	assertGameChain(t, startFEN, positions)

	want := wdlFromScore(t, positions[0].FEN, positions[0].Score, config.WinMargin)
	require.NotEqual(t, shim.Draw, want,
		"the first position must be decisive for this test")

	for i, p := range positions {
		assert.Equal(t, want, p.WDL, "position %d has the wrong WDL", i)
		assert.Equal(t, want, wdlFromScore(t, p.FEN, p.Score, config.WinMargin),
			"position %d score does not support the result", i)
	}
}

// TestGameFilterNoisy plays the same fixed-seed game with and without noisy
// position filtering. The filtered game must be a strict ordered subsequence of
// the unfiltered one, and every recorded position must have a quiet best move:
// no promotion and no capture in its own position.
func TestGameFilterNoisy(t *testing.T) {
	base := client.ClientConfig{
		SoftNodes: 2_000,
		HardNodes: 8_000_000,
	}

	start := newOpeningBoard(7, 8)
	startFEN := start.FEN()

	full := newGameGen(base, noSampling).Game(t.Context(), mustBoard(t, startFEN))

	filterConfig := base
	filterConfig.FilterNoisy = true
	filtered := newGameGen(filterConfig, noSampling).Game(t.Context(), mustBoard(t, startFEN))

	assert.Less(t, len(filtered), len(full),
		"the fixed-seed game must contain noisy positions for this test to be meaningful")

	j := 0
	for i, p := range filtered {
		// the games play out identically, the filtered records must appear in
		// the unfiltered order
		for j < len(full) && full[j].FEN != p.FEN {
			j++
		}
		require.Less(t, j, len(full), "filtered position %d is missing from the full game", i)
		require.Equal(t, full[j], p, "filtered position %d differs from the full game", i)
		j++

		pb, err := board.FromFEN(p.FEN)
		require.NoError(t, err)
		if p.BM == 0 {
			continue // the terminal position has no best move to check
		}
		assert.Equal(t, chess.NoPiece, p.BM.Promo(), "position %d records a promotion", i)
		assert.Equal(t, chess.NoPiece, pb.SquaresToPiece[p.BM.To()],
			"position %d records a capture", i)
	}
}

// TestGameFilterMate plays the same fixed-seed game with and without mate
// score filtering. The filtered game must be a strict ordered subsequence of
// the unfiltered one, and every recorded position must have a non-mate score.
func TestGameFilterMate(t *testing.T) {
	base := client.ClientConfig{
		SoftNodes: 2_000,
		HardNodes: 8_000_000,
	}

	start := newOpeningBoard(7, 8)
	startFEN := start.FEN()

	full := newGameGen(base, noSampling).Game(t.Context(), mustBoard(t, startFEN))

	filterConfig := base
	filterConfig.FilterMate = true
	filtered := newGameGen(filterConfig, noSampling).Game(t.Context(), mustBoard(t, startFEN))

	assert.Less(t, len(filtered), len(full),
		"the fixed-seed game must contain mate scores for this test to be meaningful")

	j := 0
	for i, p := range filtered {
		// the games play out identically, the filtered records must appear in
		// the unfiltered order
		for j < len(full) && full[j].FEN != p.FEN {
			j++
		}
		require.Less(t, j, len(full), "filtered position %d is missing from the full game", i)
		require.Equal(t, full[j], p, "filtered position %d differs from the full game", i)
		j++

		assert.False(t, p.Score.IsMate(), "position %d records a mate score", i)
	}
}

// TestGameFilterInCheck plays the same fixed-seed game with and without
// in-check position filtering. The filtered game must be a strict ordered
// subsequence of the unfiltered one, and the side to move must not be in check
// in any recorded position.
func TestGameFilterInCheck(t *testing.T) {
	base := client.ClientConfig{
		SoftNodes: 2_000,
		HardNodes: 8_000_000,
	}

	start := newOpeningBoard(7, 8)
	startFEN := start.FEN()

	full := newGameGen(base, noSampling).Game(t.Context(), mustBoard(t, startFEN))

	filterConfig := base
	filterConfig.FilterInCheck = true
	filtered := newGameGen(filterConfig, noSampling).Game(t.Context(), mustBoard(t, startFEN))

	assert.Less(t, len(filtered), len(full),
		"the fixed-seed game must contain in-check positions for this test to be meaningful")

	j := 0
	for i, p := range filtered {
		// the games play out identically, the filtered records must appear in
		// the unfiltered order
		for j < len(full) && full[j].FEN != p.FEN {
			j++
		}
		require.Less(t, j, len(full), "filtered position %d is missing from the full game", i)
		require.Equal(t, full[j], p, "filtered position %d differs from the full game", i)
		j++

		pb, err := board.FromFEN(p.FEN)
		require.NoError(t, err)
		assert.False(t, pb.InCheck(pb.STM), "position %d has the side to move in check", i)
	}
}

// TestGameTBCorrection plays a KRvK game that the weak search fails to win:
// it shuffles until the fifty move rule ends it, so the raw game result is a
// draw while every position is a tablebase win for White. The correction must
// override every position's WDL with the tablebase verdict, proving the
// backward walk reads each position's own reconstructed board rather than the
// final one. A full-material game is also run: every position misses and keeps
// the game result.
func TestGameTBCorrection(t *testing.T) {
	config := client.ClientConfig{
		SoftNodes: 2_000,
		HardNodes: 8_000_000,
	}
	startFEN := "4k3/8/8/8/8/8/8/R3K3 w - - 0 1"
	tb := newTablebase(t)

	plain := newGameGen(config, noSampling).Game(t.Context(), mustBoard(t, startFEN))
	corrected := newTBGameGen(config, tb, noSampling).Game(t.Context(), mustBoard(t, startFEN))

	require.Len(t, corrected, len(plain))
	for i := range plain {
		require.Equal(t, plain[i].FEN, corrected[i].FEN,
			"correction must not disturb the game at position %d", i)
	}
	assertGameChain(t, startFEN, plain)

	gameResult := plain[0].WDL
	require.Equal(t, shim.Draw, gameResult, "the fixed-seed game must end in a rule draw")

	for i, p := range corrected {
		verdict, err := tb.Lookup(mustBoard(t, p.FEN))
		require.NoError(t, err, "position %d must be in the tablebase", i)
		require.NotEqual(t, gameResult, verdict,
			"the tablebase must contradict the game result for this test to discriminate")

		assert.Equal(t, verdict, p.WDL, "position %d must carry the tablebase verdict", i)
	}

	playout := client.ClientConfig{
		SoftNodes: 2_000,
		HardNodes: 8_000_000,
	}
	start := newOpeningBoard(7, 8)
	startFEN = start.FEN()
	positions := newTBGameGen(playout, tb, noSampling).Game(t.Context(), mustBoard(t, startFEN))

	require.NotEmpty(t, positions)
	for i, p := range positions[1:] {
		assert.Equal(t, positions[0].WDL, p.WDL,
			"full material misses everywhere, position %d must keep the game result", i+1)
	}
}

// TestGameBinIx plays a full-material game (captures change the material) and
// asserts every position's BinIx equals the discretiser pipeline's output for
// that position's own board and WDL, computed independently from the recorded
// FEN chain. The game must span several bins so the test is sensitive to the
// backward walk feeding the wrong board into the pipeline.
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
	bins := make(map[int]bool)
	for i, p := range positions {
		b := mustBoard(t, p.FEN)
		want := ds.Value(sampling.BWDL{B: b, WDL: p.WDL})

		assert.Equal(t, want, p.BinIx, "position %d bin index", i)
		assert.GreaterOrEqual(t, p.BinIx, 0)
		assert.Less(t, p.BinIx, ds.Dim())
		bins[p.BinIx] = true
	}
	assert.Greater(t, len(bins), 1, "the game must span several bins to be discriminating")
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

	ctx, cancel = context.WithCancel(context.Background())
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	positions := newGameGen(config, noSampling).Game(ctx, mustBoard(t, start.FEN()))
	assert.Nil(t, positions, "a cancelled game must return nil, not partial positions")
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
