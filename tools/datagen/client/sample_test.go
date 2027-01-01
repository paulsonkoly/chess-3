package client

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/paulsonkoly/chess-3/tools/datagen/shim"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func binPositions(n int, binIx int) []shim.Position {
	out := make([]shim.Position, n)
	for i := range out {
		out[i] = shim.Position{FEN: fmt.Sprintf("p%d", i), Buckets: []int{binIx}}
	}
	return out
}

func binSplit(positions []shim.Position) (int, int) {
	var a, b int
	for _, p := range positions {
		if p.Buckets[0] == 0 {
			a++
		} else {
			b++
		}
	}
	return a, b
}

func indexOf(positions []shim.Position, fen string) int {
	for i, q := range positions {
		if q.FEN == fen {
			return i
		}
	}
	return -1
}

func TestSelectPositionsBudget(t *testing.T) {
	positions := binPositions(5, 0)

	got := selectPositions(positions, [][]int{{0}}, 0, rand.New(rand.NewPCG(1, 2)))
	assert.Equal(t, positions, got, "budget 0 disables sampling")

	got = selectPositions(positions, [][]int{{0}}, 99, rand.New(rand.NewPCG(1, 2)))
	assert.Equal(t, positions, got, "budget over the game size keeps everything")

	got = selectPositions(positions, [][]int{{0}}, 3, rand.New(rand.NewPCG(1, 2)))
	require.Len(t, got, 3)
}

func TestSelectPositionsGameOrder(t *testing.T) {
	positions := binPositions(6, 0)

	got := selectPositions(positions, [][]int{{0}}, 3, rand.New(rand.NewPCG(1, 2)))
	require.Len(t, got, 3)
	for i, p := range got[:len(got)-1] {
		assert.Less(t, indexOf(positions, p.FEN), indexOf(positions, got[i+1].FEN),
			"kept positions must preserve the game order")
	}
}

func TestSelectPositionsDispersal(t *testing.T) {
	positions := append(binPositions(3, 0), binPositions(3, 1)...)

	got := selectPositions(positions, [][]int{{5, 5}}, 2, rand.New(rand.NewPCG(1, 2)))
	require.Len(t, got, 2)
	a, b := binSplit(got)
	assert.Equal(t, 1, a)
	assert.Equal(t, 1, b, "a balanced pair of buckets must be sampled evenly")

	got = selectPositions(positions, [][]int{{0, 0}}, 4, rand.New(rand.NewPCG(1, 2)))
	require.Len(t, got, 4)
	a, b = binSplit(got)
	assert.Equal(t, 2, a)
	assert.Equal(t, 2, b, "even buckets must not dump the budget into one bucket")
}

func TestSelectPositionsUnderPopulated(t *testing.T) {
	positions := append(binPositions(3, 0), binPositions(3, 1)...)

	got := selectPositions(positions, [][]int{{0, 100}}, 2, rand.New(rand.NewPCG(1, 2)))
	require.Len(t, got, 2)
	a, b := binSplit(got)
	assert.Equal(t, 2, a)
	assert.Equal(t, 0, b)
}

func TestSelectPositionsMarginals(t *testing.T) {
	positions := []shim.Position{
		{FEN: "p1", Buckets: []int{0, 0}},
		{FEN: "p2", Buckets: []int{1, 1}},
		{FEN: "p3", Buckets: []int{0, 1}},
		{FEN: "p4", Buckets: []int{1, 0}},
	}
	counters := [][]int{{10, 0}, {0, 10}}

	got := selectPositions(positions, counters, 1, rand.New(rand.NewPCG(1, 2)))
	require.Len(t, got, 1)
	assert.Equal(t, "p4", got[0].FEN, "the lowest summed marginal counts win")
	assert.Equal(t, [][]int{{10, 1}, {1, 10}}, counters,
		"selection increments every discretiser's bucket")
}

func TestSelectPositionsDeterministic(t *testing.T) {
	positions := append(binPositions(4, 0), binPositions(4, 1)...)

	a := selectPositions(positions, [][]int{{7, 3}}, 3, rand.New(rand.NewPCG(42, 7)))
	b := selectPositions(positions, [][]int{{7, 3}}, 3, rand.New(rand.NewPCG(42, 7)))

	assert.Equal(t, a, b, "same seed must reproduce the same selection")
}

func TestSelectPositionsNoSamplers(t *testing.T) {
	positions := make([]shim.Position, 5)
	for i := range positions {
		positions[i] = shim.Position{FEN: fmt.Sprintf("p%d", i)}
	}

	got := selectPositions(positions, [][]int{}, 3, rand.New(rand.NewPCG(1, 2)))
	require.Len(t, got, 3)
}

func TestBucketsUpdate(t *testing.T) {
	b := Buckets{counters: [][]int{make([]int, 2), make([]int, 3)}}

	require.NoError(t, b.Update(shim.Buckets{}), "an empty snapshot carries no information yet")
	assert.Equal(t, [][]int{{0, 0}, {0, 0, 0}}, b.Snapshot())

	require.NoError(t, b.Update(*shim.NewBuckets([][]int{{1, 2}, {3, 4, 5}})))
	assert.Equal(t, [][]int{{1, 2}, {3, 4, 5}}, b.Snapshot())

	require.Error(t, b.Update(*shim.NewBuckets([][]int{{1, 2}})),
		"snapshot sampler count mismatch is fatal")
	require.Error(t, b.Update(*shim.NewBuckets([][]int{{1, 2}, {3, 4}})),
		"snapshot bucket count mismatch is fatal")
	require.Error(t, b.Update(*shim.NewBuckets([][]int{{9, 9}, {3, 4}})),
		"a rejected snapshot must not be partially applied")
	assert.Equal(t, [][]int{{1, 2}, {3, 4, 5}}, b.Snapshot(), "a rejected snapshot must not be applied")
}

func TestBucketsSnapshotCopy(t *testing.T) {
	b := Buckets{counters: [][]int{{1, 2}, {3, 4, 5}}}

	snap := b.Snapshot()
	snap[0][0] = 99
	snap[1][2] = 99

	assert.Equal(t, [][]int{{1, 2}, {3, 4, 5}}, b.Snapshot(), "mutating a snapshot must not affect the store")
}
