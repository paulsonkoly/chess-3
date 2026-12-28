package client_test

import (
	"context"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/move"
	"github.com/paulsonkoly/chess-3/movegen"
	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/tools/datagen/client"
	"github.com/paulsonkoly/chess-3/transp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newOpeningGen builds an OpeningGen fully driven by the given PCG seed, so the
// whole opening sequence is deterministic and reproducible.
func newOpeningGen(seed uint64, depth, margin, softNodes int) *client.OpeningGen {
	return newOpeningGenWithAlternate(seed, depth, margin, softNodes, false)
}

func newOpeningGenWithAlternate(seed uint64, depth, margin, softNodes int, alternate bool) *client.OpeningGen {
	s := search.New(1 * transp.MegaBytes)
	rnd := rand.New(rand.NewPCG(seed, 0))
	config := client.ClientConfig{
		OpeningDepth:     depth,
		OpeningMargin:    margin,
		OpeningAlternate: alternate,
		SoftNodes:        softNodes,
		HardNodes:        8_000_000,
	}
	return client.NewOpeningGen(&config, s, rnd, nil)
}

// legalMoveCount counts the fully legal moves of b.
func legalMoveCount(b *board.Board) int {
	ms := move.NewStore()
	ms.Push()
	movegen.Noisy(ms, b)
	movegen.Quiet(ms, b)

	cnt := 0
	for _, mw := range ms.Frame() {
		rev := b.MakeMove(mw.Move)
		if !b.InCheck(b.STM.Flip()) { // pseudo legality check
			cnt++
		}
		b.UndoMove(mw.Move, rev)
	}
	return cnt
}

// assertOpeningInvariants asserts the properties every opening position must
// have, independent of the configuration:
//
//   - the position is legal (reachable from startpos)
//   - the side to move matches the opening depth parity: startpos has White to
//     move and every played move flips it, so even depth -> White, odd -> Black
//   - the opening depth was fully played out, which shows in the FEN move
//     counters
//   - the side to move is neither mated nor stalemated: the game generator
//     would immediately abort such a game
func assertOpeningInvariants(t *testing.T, b *board.Board, depth int) {
	t.Helper()

	require.NoError(t, b.Valid(), "generated opening position is not valid")

	wantSTM := chess.Color(depth % 2) // White == 0, Black == 1
	assert.Equal(t, wantSTM, b.STM,
		"opening depth %d should leave %s to move", depth, wantSTM)

	fenFields := strings.Fields(b.FEN())
	require.Len(t, fenFields, 6)

	// plies since the last capture or pawn move can not exceed the opening depth
	if clock, err := strconv.Atoi(fenFields[4]); assert.NoError(t, err) {
		assert.LessOrEqual(t, clock, depth, "halfmove clock must not exceed the opening depth")
	}

	// one fullmove per black move
	if fullmove, err := strconv.Atoi(fenFields[5]); assert.NoError(t, err) {
		assert.Equal(t, 1+depth/2, fullmove, "fullmove number must match the opening depth")
	}

	assert.Positive(t, legalMoveCount(b),
		"opening must not be mated or stalemated for the side to move")
}

func TestOpening(t *testing.T) {
	for depth := range 10 {
		og := newOpeningGen(1, depth, -1, 0)

		b := og.Opening(t.Context())
		assertOpeningInvariants(t, b, depth)

		if depth == 0 {
			assert.Equal(t, chess.StartPosFEN, b.FEN(), "opening depth 0 must return startpos")
		}
	}
}

// TestOpeningAlternate asserts that with OpeningAlternate enabled consecutive
// openings alternate between OpeningDepth and OpeningDepth+1.
func TestOpeningAlternate(t *testing.T) {
	const depth = 8
	og := newOpeningGenWithAlternate(1, depth, -1, 0, true)

	for i := range 4 {
		want := depth
		if i%2 == 0 {
			want = depth + 1
		}

		b := og.Opening(t.Context())
		require.NotNil(t, b)
		assertOpeningInvariants(t, b, want)
	}
}

// TestOpeningAlternateRetriesKeepDepth asserts that a retry of a rejected
// opening attempt keeps the depth selected at the start of the game.
func TestOpeningAlternateRetriesKeepDepth(t *testing.T) {
	const (
		depth     = 8
		margin    = 20
		softNodes = 15_000
	)
	og := newOpeningGenWithAlternate(1, depth, margin, softNodes, true)

	for i := range 4 {
		want := depth
		if i%2 == 0 {
			want = depth + 1
		}

		b := og.Opening(t.Context())
		require.NotNil(t, b)
		assertOpeningInvariants(t, b, want)
	}
}

// TestOpeningScoreWithinMargin asserts that with a margin configured, the
// opening generator only returns balanced positions. The search score is from
// the side to move's perspective, but the margin is symmetric around zero, so
// the assertion holds for both parities.
// TestOpeningCancel pins the cancellation contract: a cancelled context makes
// Opening return nil instead of an opening.
func TestOpeningCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	assert.Nil(t, newOpeningGen(1, 8, -1, 0).Opening(ctx))
}

func TestOpeningScoreWithinMargin(t *testing.T) {
	const (
		margin    = 100
		softNodes = 15_000
		depth     = 8
	)

	og := newOpeningGen(1, depth, margin, softNodes)
	s := search.New(1 * transp.MegaBytes)

	for i := range 3 {
		b := og.Opening(t.Context())
		assertOpeningInvariants(t, b, depth)

		score, _, _ := s.Go(b,
			search.WithSoftNodes(softNodes),
			search.WithNodes(8_000_000),
			search.WithOutput(nil))

		assert.False(t, score.IsMate(),
			"opening %d scored as mate, margin filter let an unbalanced opening through", i)
		assert.LessOrEqual(t, score, chess.Score(margin),
			"opening %d score exceeds the margin", i)
		assert.GreaterOrEqual(t, score, chess.Score(-margin),
			"opening %d score exceeds the margin", i)
	}
}

// TestOpeningDeterministic asserts that the opening sequence is a pure function
// of the random seed: the same seed reproduces the same opening, a different
// seed gives a different one. This matters for debugging datagen runs.
func TestOpeningDeterministic(t *testing.T) {
	sameSeedA := newOpeningGen(42, 8, -1, 0)
	sameSeedB := newOpeningGen(42, 8, -1, 0)
	otherSeed := newOpeningGen(43, 8, -1, 0)

	bA := sameSeedA.Opening(t.Context())
	bB := sameSeedB.Opening(t.Context())
	bC := otherSeed.Opening(t.Context())

	assert.Equal(t, bA.FEN(), bB.FEN(), "same seed must reproduce the same opening")
	assert.NotEqual(t, bA.FEN(), bC.FEN(), "different seeds must give different openings")
}

// TestOpeningUnique asserts that consecutive openings from one generator are
// distinct positions. Random move sequences can theoretically transpose back
// into each other, but with a fixed seed this is deterministic: if this fails,
// pick a seed where it doesn't rather than weakening the assertion.
func TestOpeningUnique(t *testing.T) {
	const openings = 5

	og := newOpeningGen(1, 8, -1, 0)

	seen := make(map[string]bool, openings)
	for i := range openings {
		b := og.Opening(t.Context())
		assertOpeningInvariants(t, b, 8)

		fen := b.FEN()
		assert.False(t, seen[fen], "opening %d duplicates a previous opening", i)
		seen[fen] = true
	}
}
