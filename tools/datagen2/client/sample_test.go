package client

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func binPositions(n int, binIx int) []shim.Position {
	out := make([]shim.Position, n)
	for i := range out {
		out[i] = shim.Position{FEN: fmt.Sprintf("p%d", i), BinIx: binIx}
	}
	return out
}

func binSplit(positions []shim.Position) (int, int) {
	var a, b int
	for _, p := range positions {
		if p.BinIx == 0 {
			a++
		} else {
			b++
		}
	}
	return a, b
}

func indexOf(ps []shim.Position, p shim.Position) int {
	for i, q := range ps {
		if q == p {
			return i
		}
	}
	return -1
}

func TestSelectPositionsBudget(t *testing.T) {
	positions := binPositions(5, 0)

	got := selectPositions(positions, []int{0}, 0, rand.New(rand.NewPCG(1, 2)))
	assert.Equal(t, positions, got, "budget 0 disables sampling")

	got = selectPositions(positions, []int{0}, 99, rand.New(rand.NewPCG(1, 2)))
	assert.Equal(t, positions, got, "budget over the game size keeps everything")

	got = selectPositions(positions, []int{0}, 3, rand.New(rand.NewPCG(1, 2)))
	require.Len(t, got, 3)
}

func TestSelectPositionsGameOrder(t *testing.T) {
	positions := binPositions(6, 0)

	got := selectPositions(positions, []int{0}, 3, rand.New(rand.NewPCG(1, 2)))
	require.Len(t, got, 3)
	for i, p := range got[:len(got)-1] {
		assert.Less(t, indexOf(positions, p), indexOf(positions, got[i+1]),
			"kept positions must preserve the game order")
	}
}

func TestSelectPositionsDispersal(t *testing.T) {
	// two bins with equal counters and ties broken randomly: the local counter
	// increments must still disperse the budget one per pick alternating
	positions := append(binPositions(3, 0), binPositions(3, 1)...)

	got := selectPositions(positions, []int{5, 5}, 2, rand.New(rand.NewPCG(1, 2)))
	require.Len(t, got, 2)
	a, b := binSplit(got)
	assert.Equal(t, 1, a)
	assert.Equal(t, 1, b, "a balanced pair of buckets must be sampled evenly")

	got = selectPositions(positions, []int{0, 0}, 4, rand.New(rand.NewPCG(1, 2)))
	require.Len(t, got, 4)
	a, b = binSplit(got)
	assert.Equal(t, 2, a)
	assert.Equal(t, 2, b, "even buckets must not dump the budget into one bucket")
}

func TestSelectPositionsUnderPopulated(t *testing.T) {
	positions := append(binPositions(3, 0), binPositions(3, 1)...)

	// bin 0 is globally starved, bin 1 is saturated: the budget must go to bin
	// 0 even though its local counter rises as we pick from it
	got := selectPositions(positions, []int{0, 100}, 2, rand.New(rand.NewPCG(1, 2)))
	require.Len(t, got, 2)
	a, b := binSplit(got)
	assert.Equal(t, 2, a)
	assert.Equal(t, 0, b)
}

func TestSelectPositionsDeterministic(t *testing.T) {
	positions := append(binPositions(4, 0), binPositions(4, 1)...)
	counters := []int{7, 3}

	a := selectPositions(positions, counters, 3, rand.New(rand.NewPCG(42, 7)))
	b := selectPositions(positions, counters, 3, rand.New(rand.NewPCG(42, 7)))

	assert.Equal(t, a, b, "same seed must reproduce the same selection")
}

func TestBucketsUpdate(t *testing.T) {
	b := Buckets{counters: make([]int, 4)}

	require.NoError(t, b.Update(shim.Buckets{}), "an empty snapshot carries no information yet")
	assert.Equal(t, []int{0, 0, 0, 0}, b.Snapshot())

	require.NoError(t, b.Update(shim.Buckets{Count: []int32{1, 2, 3, 4}}))
	assert.Equal(t, []int{1, 2, 3, 4}, b.Snapshot())

	require.Error(t, b.Update(shim.Buckets{Count: []int32{1, 2, 3}}),
		"snapshot size mismatch is fatal")
	assert.Equal(t, []int{1, 2, 3, 4}, b.Snapshot(), "a rejected snapshot must not be applied")
}

func TestBucketsSnapshotCopy(t *testing.T) {
	b := Buckets{counters: []int{1, 2, 3}}

	snap := b.Snapshot()
	snap[0] = 99

	assert.Equal(t, []int{1, 2, 3}, b.Snapshot(), "mutating a snapshot must not affect the store")
}
