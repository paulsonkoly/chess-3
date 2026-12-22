package sampling_test

import (
	"testing"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/tools/datagen2/sampling"
	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustBoard(t *testing.T, fen string) *board.Board {
	t.Helper()
	b, err := board.FromFEN(fen)
	require.NoError(t, err)
	return b
}

type stub struct {
	dim   int
	value int
}

func (s stub) Dim() int      { return s.dim }
func (s stub) Value(any) int { return s.value }

// TestCombinedEmpty pins the all-sampling-disabled case: a Combined built from
// no discretisers has a single bucket and maps every datum to bin 0.
func TestCombinedEmpty(t *testing.T) {
	c := sampling.NewCombined()

	assert.Equal(t, 1, c.Dim())
	assert.Equal(t, 0, c.Value(nil))

	b := mustBoard(t, chess.StartPosFEN)
	assert.Equal(t, 0, c.Value(sampling.BWDL{B: b, WDL: shim.WhiteWins}),
		"real datagen data must land in bin 0 when sampling is disabled")
}

// TestCombinedLayout pins the bin layout of the cross combination: the last
// discretiser is the least significant bucket. NewCombined(a, b) with Dim(a)=2
// and Dim(b)=3 maps (a, b) -> b + a*3.
func TestCombinedLayout(t *testing.T) {
	assert.Equal(t, 6, sampling.NewCombined(stub{dim: 2}, stub{dim: 3}).Dim())

	for a := range 2 {
		for b := range 3 {
			c := sampling.NewCombined(stub{dim: 2, value: a}, stub{dim: 3, value: b})
			assert.Equal(t, b+a*3, c.Value(nil), "a=%d b=%d", a, b)
		}
	}
}

// TestPhase pins the phase buckets. Non king material sums to at most 78
// (8P + 2N + 2B + 2R + Q per side), the divisor is 18, so the natural range is
// {0..4} and the sparse top bucket (material >= 72) is merged into bucket 3:
// Value = min(total/18, 3), Dim = 4.
func TestPhase(t *testing.T) {
	phase := sampling.Phase{}
	assert.Equal(t, 4, phase.Dim())

	for _, tt := range []struct {
		fen  string
		want int
	}{
		{"k7/8/8/8/8/8/8/K7 w - - 0 1", 0},                      // 0
		{"k7/Q7/8/8/8/8/PPPPPPPP/K7 w - - 0 1", 0},              // 17, bucket 0 upper
		{"k7/RN4NR/PP6/8/8/8/8/K7 w - - 0 1", 1},                // 18, bucket 1 lower
		{"k7/RN4NR/Q7/PP6/PPPPPPPP/K7 w - - 0 1", 1},            // 35, bucket 1 upper
		{"k7/RN4NR/Q7/PPP5/PPPPPPPP/K7 w - - 0 1", 2},           // 36, bucket 2 lower
		{"k7/RN4NR/Q7/PPP5/RN4NR/PP6/PPPPPPPP/K7 w - - 0 1", 3}, // 54, bucket 3 lower
		{chess.StartPosFEN, 3},                                  // 78 -> 4, clamped to 3
		{"QQ6/QQ6/QQ6/QQ6/Q7/8/8/K6k w - - 0 1", 3},             // 81 promoted -> 4, clamped to 3
	} {
		assert.Equal(t, tt.want, phase.Value(sampling.BWDL{B: mustBoard(t, tt.fen)}), tt.fen)
	}

	assert.Panics(t, func() { phase.Value("junk") }, "a non BWDL datum is a programming error")
}

// TestOutcome pins the outcome buckets: Draw=0, WhiteWins=1, BlackWins=2.
func TestOutcome(t *testing.T) {
	o := sampling.Outcome{}
	assert.Equal(t, 3, o.Dim())

	assert.Equal(t, 0, o.Value(sampling.BWDL{WDL: shim.Draw}))
	assert.Equal(t, 1, o.Value(sampling.BWDL{WDL: shim.WhiteWins}))
	assert.Equal(t, 2, o.Value(sampling.BWDL{WDL: shim.BlackWins}))

	assert.Panics(t, func() { o.Value("junk") }, "a non BWDL datum is a programming error")
}

// TestImbalance pins the imbalance buckets: the absolute material difference
// clamped to {0, 1}. The 1 vs 5 case pins that black material is counted.
func TestImbalance(t *testing.T) {
	imb := sampling.Imbalance{}
	assert.Equal(t, 2, imb.Dim())

	for _, tt := range []struct {
		fen  string
		want int
	}{
		{"k7/8/8/8/8/8/8/K7 w - - 0 1", 0},   // bare kings
		{"k7/n7/8/8/8/8/N7/K7 w - - 0 1", 0}, // 3 vs 3
		{"k7/r7/8/8/8/8/P7/K7 w - - 0 1", 1}, // 1 vs 5
		{"k7/QQ6/8/8/8/8/8/K7 w - - 0 1", 1}, // 18 vs 0, clamped
	} {
		assert.Equal(t, tt.want, imb.Value(sampling.BWDL{B: mustBoard(t, tt.fen)}), tt.fen)
	}

	assert.Panics(t, func() { imb.Value("junk") }, "a non BWDL datum is a programming error")
}
