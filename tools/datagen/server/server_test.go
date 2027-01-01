package server

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/paulsonkoly/chess-3/tools/datagen/shim"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func bucketCounts(b *shim.Buckets) [][]int {
	out := make([][]int, b.Len())
	for i := range out {
		out[i] = make([]int, b.Dim(i))
		for j := range out[i] {
			out[i][j] = b.At(i, j)
		}
	}
	return out
}

func validGameConfig() shim.GameConfig {
	return shim.GameConfig{
		SoftNodes: 15_000,
		HardNodes: 8_000_000,

		Draw:       true,
		DrawAfter:  40,
		DrawMargin: 20,
		DrawCount:  4,

		Win:       true,
		WinAfter:  40,
		WinMargin: 600,
		WinCount:  4,

		OpeningDepth:  8,
		OpeningMargin: -1,

		SamplePerGame: 15,
	}
}

// TestEpdWriter pins the acceptance policy. A position is written iff its
// bucket counter is at most slack above the least filled one, which bounds the
// final imbalance per bucket at slack+1; with slack 0 that is exactly the
// strict balance policy. Bins from a misconfigured client that exceed the
// counter range are skipped, and the counters only ever reflect written
// positions, so the snapshot fed back to the clients always describes the
// database and not the raw arrivals. Written positions land in the epd file in
// acceptance order as "FEN; wdl" with wdl in {0.0, 0.5, 1.0}.
func TestEpdWriter(t *testing.T) {
	epdPath := filepath.Join(t.TempDir(), "data.epd")
	out, err := os.Create(epdPath)
	require.NoError(t, err)

	names := []string{"outcome"}
	counters := [][]int{make([]int, 3)}
	input := make(chan *shim.Positions)
	output := make(chan *shim.Buckets)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- epdWriter(ctx, out, names, counters, 0, 0, input, output) }()

	w := func(fen string, wdl shim.WDL, bin int) shim.Position {
		return shim.Position{FEN: fen, WDL: wdl, Buckets: []int{bin}}
	}
	batch := func(ps ...shim.Position) {
		input <- &shim.Positions{Positions: ps}
		got := bucketCounts(<-output)
		assert.Equal(t, counters, got, "after batch %s", ps)
	}

	// all tied: everything is accepted
	batch(w("a", shim.Draw, 0))                                             // [1 0 0]
	batch(w("b", shim.WhiteWins, 1), w("c", shim.BlackWins, 2))             // [1 1 1]
	batch(w("d", shim.Draw, 1), w("e", shim.Draw, 1), w("x", shim.Draw, 5)) // [1 2 1], out of range bin 5 skipped
	batch(w("f", shim.Draw, 1))                                             // [1 2 1]: bin 1 is the unique max, rejected
	batch(w("g", shim.Draw, 0), w("h", shim.Draw, 2))                       // [2 2 2]: strictly below the max catches up
	batch(w("i", shim.WhiteWins, 0))                                        // [3 2 2]: all tied, any bin may take the lead
	batch(w("j", shim.WhiteWins, 0))                                        // [3 2 2]: bin 0 is the unique max again, rejected
	batch(
		w("k", shim.WhiteWins, 1), w("l", shim.BlackWins, 2),
		w("m", shim.WhiteWins, 1), w("n", shim.BlackWins, 2),
		w("o", shim.Draw, 0),
	) // [4 4 4]: mid batch tie break, all tied again

	cancel()
	require.NoError(t, <-done, "epdWriter must exit cleanly on cancellation")

	data, err := os.ReadFile(epdPath)
	require.NoError(t, err)

	expected := `a; 0.5
b; 1.0
c; 0.0
d; 0.5
g; 0.5
h; 0.5
i; 1.0
k; 1.0
l; 0.0
m; 1.0
n; 0.0
o; 0.5
`
	assert.Equal(t, expected, string(data), "only accepted positions are written, in acceptance order")
}

// TestEpdWriterPositionsTarget pins the stop condition: the writer exits
// cleanly once the target number of positions has been written, stopping mid
// batch so the file never exceeds the target, and still replying to the
// in flight SendPositions call so the grpc handler never waits on an exited
// writer.
func TestEpdWriterPositionsTarget(t *testing.T) {
	epdPath := filepath.Join(t.TempDir(), "data.epd")
	out, err := os.Create(epdPath)
	require.NoError(t, err)

	names := []string{"outcome"}
	counters := [][]int{make([]int, 3)}
	input := make(chan *shim.Positions)
	output := make(chan *shim.Buckets)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- epdWriter(ctx, out, names, counters, 3, 0, input, output) }()

	w := func(fen string, bin int) shim.Position {
		return shim.Position{FEN: fen, WDL: shim.Draw, Buckets: []int{bin}}
	}

	// 2 accepted, target not reached yet
	input <- &shim.Positions{Positions: []shim.Position{w("a", 0), w("b", 1)}}
	assert.Equal(t, [][]int{{1, 1, 0}}, bucketCounts(<-output))

	// bin 2 is the only one strictly below the max: 1 accepted hits the target
	// inside the batch, the second position is not written and the batch still
	// gets its reply
	input <- &shim.Positions{Positions: []shim.Position{w("c", 2), w("d", 2)}}
	assert.Equal(t, [][]int{{1, 1, 1}}, bucketCounts(<-output))

	require.NoError(t, <-done, "writer must exit cleanly once the target is reached")

	data, err := os.ReadFile(epdPath)
	require.NoError(t, err)

	expected := `a; 0.5
b; 0.5
c; 0.5
`
	assert.Equal(t, expected, string(data), "exactly the target number of positions are written")

	cancel()
}

// TestEpdWriterSlack pins the slack policy: a bucket may run up to slack above
// the least filled one before it starts rejecting, and the least filled bucket
// always accepts, so the final imbalance per bucket is bounded at slack+1. The
// burst up front is what the strict policy would have rejected.
func TestEpdWriterSlack(t *testing.T) {
	epdPath := filepath.Join(t.TempDir(), "data.epd")
	out, err := os.Create(epdPath)
	require.NoError(t, err)

	names := []string{"outcome"}
	counters := [][]int{make([]int, 3)}
	input := make(chan *shim.Positions)
	output := make(chan *shim.Buckets)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- epdWriter(ctx, out, names, counters, 0, 2, input, output) }()

	w := func(fen string, bin int) shim.Position {
		return shim.Position{FEN: fen, WDL: shim.Draw, Buckets: []int{bin}}
	}
	batch := func(ps ...shim.Position) {
		input <- &shim.Positions{Positions: ps}
		got := bucketCounts(<-output)
		assert.Equal(t, counters, got, "after batch %s", ps)
	}

	batch(w("a", 0))                       // [1 0 0]
	batch(w("b", 0), w("c", 0))            // [3 0 0]: slack 2 lets bin 0 burst ahead
	batch(w("d", 0))                       // [3 0 0]: bin 0 is slack above the min now, rejected
	batch(w("e", 1), w("f", 1), w("g", 1)) // [3 3 0]: catch up to the burst
	batch(w("h", 1))                       // [3 3 0]: rejected at the bound
	batch(w("i", 2), w("j", 2), w("k", 2)) // [3 3 3]: all tied again
	batch(w("l", 2))                       // [3 3 4]: all tied, any bin may take the lead
	batch(w("m", 0), w("n", 1))            // [4 4 4]

	cancel()
	require.NoError(t, <-done, "epdWriter must exit cleanly on cancellation")

	data, err := os.ReadFile(epdPath)
	require.NoError(t, err)

	expected := `a; 0.5
b; 0.5
c; 0.5
e; 0.5
f; 0.5
g; 0.5
i; 0.5
j; 0.5
k; 0.5
l; 0.5
m; 0.5
n; 0.5
`
	assert.Equal(t, expected, string(data))
}

func TestEpdWriterIndependentMarginals(t *testing.T) {
	epdPath := filepath.Join(t.TempDir(), "data.epd")
	out, err := os.Create(epdPath)
	require.NoError(t, err)

	names := []string{"phase", "outcome"}
	counters := [][]int{make([]int, 2), make([]int, 2)}
	input := make(chan *shim.Positions)
	output := make(chan *shim.Buckets)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- epdWriter(ctx, out, names, counters, 0, 0, input, output) }()

	w := func(fen string, bins ...int) shim.Position {
		return shim.Position{FEN: fen, WDL: shim.Draw, Buckets: bins}
	}
	batch := func(ps ...shim.Position) [][]int {
		input <- &shim.Positions{Positions: ps}
		return bucketCounts(<-output)
	}

	assert.Equal(t, [][]int{{1, 0}, {1, 0}}, batch(w("a", 0, 0)))
	assert.Equal(t, [][]int{{1, 0}, {1, 0}}, batch(w("b", 0, 1)),
		"a rejected phase must not increment the accepted outcome")
	assert.Equal(t, [][]int{{1, 0}, {1, 0}}, batch(w("c", 1, 0)),
		"a rejected outcome must not increment the accepted phase")
	assert.Equal(t, [][]int{{1, 0}, {1, 0}}, batch(w("x", 0, 5)),
		"an out of range bucket skips the position")
	assert.Equal(t, [][]int{{1, 0}, {1, 0}}, batch(w("y", 0)),
		"a missing bucket skips the position")
	assert.Equal(t, [][]int{{1, 1}, {1, 1}}, batch(w("d", 1, 1)))

	cancel()
	require.NoError(t, <-done)

	data, err := os.ReadFile(epdPath)
	require.NoError(t, err)
	assert.Equal(t, "a; 0.5\nd; 0.5\n", string(data))
}

func TestEpdWriterNoSamplers(t *testing.T) {
	epdPath := filepath.Join(t.TempDir(), "data.epd")
	out, err := os.Create(epdPath)
	require.NoError(t, err)

	input := make(chan *shim.Positions)
	output := make(chan *shim.Buckets)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- epdWriter(ctx, out, nil, nil, 0, 0, input, output) }()

	input <- &shim.Positions{Positions: []shim.Position{
		{FEN: "a", WDL: shim.Draw},
		{FEN: "b", WDL: shim.WhiteWins},
	}}
	assert.Empty(t, bucketCounts(<-output))

	cancel()
	require.NoError(t, <-done)

	data, err := os.ReadFile(epdPath)
	require.NoError(t, err)
	assert.Equal(t, "a; 0.5\nb; 1.0\n", string(data))
}

func TestValidate(t *testing.T) {
	good := func() *ServerConfig {
		return &ServerConfig{
			GameConfig: validGameConfig(),
		}
	}

	t.Run("defaults", func(t *testing.T) {
		assert.NoError(t, good().validate())
	})

	t.Run("soft nodes", func(t *testing.T) {
		cfg := good()
		cfg.SoftNodes = 0
		assert.Error(t, cfg.validate())

		cfg = good()
		cfg.HardNodes = 100
		cfg.SoftNodes = 200
		assert.Error(t, cfg.validate(), "soft nodes above hard nodes")
	})

	t.Run("draw adjudication", func(t *testing.T) {
		cfg := good()
		cfg.Draw = true
		cfg.DrawCount = 0
		assert.Error(t, cfg.validate())

		cfg = good()
		cfg.Draw = true
		cfg.DrawAfter = -1
		assert.Error(t, cfg.validate())

		cfg = good()
		cfg.Draw = true
		cfg.DrawMargin = -1
		assert.Error(t, cfg.validate())

		// disabled draw adjudication skips its checks
		cfg = good()
		cfg.Draw = false
		cfg.DrawCount = 0
		assert.NoError(t, cfg.validate())
	})

	t.Run("win adjudication", func(t *testing.T) {
		cfg := good()
		cfg.Win = true
		cfg.WinCount = 0
		assert.Error(t, cfg.validate())

		cfg = good()
		cfg.Win = true
		cfg.WinAfter = -1
		assert.Error(t, cfg.validate())

		cfg = good()
		cfg.Win = true
		cfg.WinMargin = -1
		assert.Error(t, cfg.validate())

		cfg = good()
		cfg.Win = false
		cfg.WinCount = 0
		assert.NoError(t, cfg.validate())
	})

	t.Run("opening margin", func(t *testing.T) {
		cfg := good()
		cfg.OpeningMargin = -2
		assert.Error(t, cfg.validate(), "negative margins other than -1 can never match a score")

		cfg = good()
		cfg.OpeningMargin = -1
		assert.NoError(t, cfg.validate())
	})

	t.Run("sample per game", func(t *testing.T) {
		cfg := good()
		cfg.SamplePerGame = -1
		assert.Error(t, cfg.validate())
	})

	t.Run("positions", func(t *testing.T) {
		cfg := good()
		cfg.positions = -1
		assert.Error(t, cfg.validate())
	})

	t.Run("slack", func(t *testing.T) {
		cfg := good()
		cfg.slack = -1
		assert.Error(t, cfg.validate())
	})
}
