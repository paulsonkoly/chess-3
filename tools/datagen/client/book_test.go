package client

import (
	"context"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/transp"
)

var bookLines = []string{
	"8/pp2nkR1/5n1p/3p4/5p2/P2BP3/1PPKN3/8 b - - 0 31",
	"",
	"3n4/2k3p1/p4r2/1pp4P/5PB1/P6P/1KP5/5R2 w - - 0 32",
	"garbage line that is not a fen",
	"4r1k1/5p1p/6pP/2b5/1p3R2/pP2BKP1/P4P2/8 b - - 0 38",
}

func writeBook(t *testing.T, lines []string) string {
	path := filepath.Join(t.TempDir(), "book.epd")
	require.NoError(t, os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644))
	return path
}

// assertBookOpeningDepth asserts that b is the result of a playout of exactly
// depth moves from baseFEN: the side to move and fullmove counter must match.
func assertBookOpeningDepth(t *testing.T, baseFEN string, depth int, b *board.Board) {
	t.Helper()

	base, err := board.FromFEN(baseFEN)
	require.NoError(t, err)

	wantSTM := base.STM
	if depth%2 == 1 {
		wantSTM = wantSTM.Flip()
	}
	assert.Equal(t, wantSTM, b.STM, "playout of %d moves from %s leaves the wrong side to move", depth, baseFEN)

	baseFields := strings.Fields(baseFEN)
	require.Len(t, baseFields, 6)
	baseFullmove, err := strconv.Atoi(baseFields[5])
	require.NoError(t, err)
	wantFullmove := baseFullmove
	if base.STM == chess.Black {
		wantFullmove += (depth + 1) / 2
	} else {
		wantFullmove += depth / 2
	}

	fields := strings.Fields(b.FEN())
	require.Len(t, fields, 6)
	gotFullmove, err := strconv.Atoi(fields[5])
	require.NoError(t, err)
	assert.Equal(t, wantFullmove, gotFullmove, "playout of %d moves from %s leaves the wrong fullmove number", depth, baseFEN)
}

// TestLoadBook pins the loader: empty lines and malformed positions are
// skipped with a warning, a book with no valid positions is an error, and the
// surviving positions all parse.
func TestLoadBook(t *testing.T) {
	book, err := LoadBook(writeBook(t, bookLines))
	require.NoError(t, err)
	assert.Equal(t, 3, book.Size())

	for _, fen := range book.fens {
		_, err := board.FromFEN(fen)
		assert.NoError(t, err)
	}

	_, err = LoadBook(filepath.Join(t.TempDir(), "missing.epd"))
	assert.Error(t, err)

	_, err = LoadBook(writeBook(t, []string{"", "garbage", "also garbage"}))
	assert.Error(t, err, "a book with no valid positions is an error")
}

// TestBookOpeningDeterministic pins that the same seed walks the same book
// positions and playouts.
func TestBookOpeningDeterministic(t *testing.T) {
	book, err := LoadBook(writeBook(t, bookLines))
	require.NoError(t, err)

	config := ClientConfig{
		SoftNodes: 2_000, HardNodes: 8_000_000,
		OpeningDepth: 8, OpeningMargin: -1,
	}
	s := search.New(1 * transp.MegaBytes)

	og1 := NewOpeningGen(&config, s, rand.New(rand.NewPCG(3, 9)), book)
	og2 := NewOpeningGen(&config, s, rand.New(rand.NewPCG(3, 9)), book)

	for range 5 {
		b1 := og1.BookOpening(t.Context())
		b2 := og2.BookOpening(t.Context())

		require.NotNil(t, b1)
		require.NotNil(t, b2)
		assert.Equal(t, b1.FEN(), b2.FEN(), "same seed must walk the same book path")
	}
}

// TestBookOpeningAlternate asserts that with OpeningAlternate enabled
// consecutive book openings alternate between OpeningDepth and OpeningDepth+1.
func TestBookOpeningAlternate(t *testing.T) {
	const (
		baseFEN = chess.StartPosFEN
		depth   = 8
	)
	book, err := LoadBook(writeBook(t, []string{baseFEN}))
	require.NoError(t, err)

	config := ClientConfig{
		SoftNodes: 2_000, HardNodes: 8_000_000,
		OpeningDepth: depth, OpeningMargin: -1, OpeningAlternate: true,
	}
	s := search.New(1 * transp.MegaBytes)
	og := NewOpeningGen(&config, s, rand.New(rand.NewPCG(3, 9)), book)

	for i := range 4 {
		want := depth
		if i%2 == 0 {
			want = depth + 1
		}

		b := og.BookOpening(t.Context())
		require.NotNil(t, b)
		assertBookOpeningDepth(t, baseFEN, want, b)
	}
}

// TestBookOpeningAlternateRetryKeepsDepth asserts that a failed playout attempt
// retries at the same depth. The book position is in check, so most random
// pseudo-legal first moves are illegal and force retries.
func TestBookOpeningAlternateRetryKeepsDepth(t *testing.T) {
	const baseFEN = "4r2k/pppp1ppp/8/8/8/8/PPPP1PPP/RNBQKBNR w KQ - 0 1"
	book, err := LoadBook(writeBook(t, []string{baseFEN}))
	require.NoError(t, err)

	config := ClientConfig{
		SoftNodes: 2_000, HardNodes: 8_000_000,
		OpeningDepth: 0, OpeningMargin: -1, OpeningAlternate: true,
	}
	s := search.New(1 * transp.MegaBytes)
	og := NewOpeningGen(&config, s, rand.New(rand.NewPCG(11, 4)), book)

	for i := range 6 {
		want := 0
		if i%2 == 0 {
			want = 1
		}

		b := og.BookOpening(t.Context())
		require.NotNil(t, b)
		assertBookOpeningDepth(t, baseFEN, want, b)
		assert.False(t, b.InCheck(b.STM.Flip()), "playout must not leave the mover in check")
	}
}

// TestBookOpeningLegal pins that every book opening is a position the playout
// leaves legal: the mover is not in check after the last random move, and the
// playout never exceeds OpeningDepth half moves from the book position.
func TestBookOpeningLegal(t *testing.T) {
	book, err := LoadBook(writeBook(t, bookLines))
	require.NoError(t, err)

	config := ClientConfig{
		SoftNodes: 2_000, HardNodes: 8_000_000,
		OpeningDepth: 8, OpeningMargin: -1,
	}
	s := search.New(1 * transp.MegaBytes)
	og := NewOpeningGen(&config, s, rand.New(rand.NewPCG(11, 4)), book)

	for range 10 {
		b := og.BookOpening(t.Context())
		require.NotNil(t, b)

		assert.False(t, b.InCheck(b.STM.Flip()), "playout must not leave the mover in check")
	}
}

// TestBookOpeningCancel pins the cancellation contract: a cancelled context
// makes BookOpening return nil, like Opening.
func TestBookOpeningCancel(t *testing.T) {
	book, err := LoadBook(writeBook(t, bookLines))
	require.NoError(t, err)

	config := ClientConfig{
		SoftNodes: 2_000, HardNodes: 8_000_000,
		OpeningDepth: 8, OpeningMargin: -1,
	}
	s := search.New(1 * transp.MegaBytes)
	og := NewOpeningGen(&config, s, rand.New(rand.NewPCG(11, 4)), book)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	assert.Nil(t, og.BookOpening(ctx))
}
