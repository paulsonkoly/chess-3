package client

import (
	"fmt"
	"math/rand/v2"
	"sync"

	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
)

type Buckets struct {
	sync.RWMutex
	counters []int
}

var buckets Buckets

func (b *Buckets) Snapshot() []int {
	b.RLock()
	defer b.RUnlock()

	out := make([]int, len(b.counters))
	copy(out, b.counters)
	return out
}

func (b *Buckets) Update(snap shim.Buckets) error {
	b.Lock()
	defer b.Unlock()

	if len(snap.Count) == 0 {
		return nil
	}

	if len(snap.Count) != len(b.counters) {
		return fmt.Errorf("buckets: server snapshot size %d does not match %d", len(snap.Count), len(b.counters))
	}

	for i, c := range snap.Count {
		b.counters[i] = int(c)
	}

	return nil
}

func selectPositions(positions []shim.Position, counters []int, k int, rnd *rand.Rand) []shim.Position {
	if k <= 0 || len(positions) <= k {
		return positions
	}

	local := make([]int, len(counters))
	copy(local, counters)

	maxBin := len(counters) - 1
	for _, p := range positions {
		maxBin = max(maxBin, p.BinIx)
	}
	byBin := make([][]int, maxBin+1)
	for i, p := range positions {
		byBin[p.BinIx] = append(byBin[p.BinIx], i)
	}

	chosen := make([]bool, len(positions))
	bestBins := make([]int, 0, len(byBin))
	kept := 0

	for kept < k {
		bestBins = bestBins[:0]
		minCnt := -1
		for bin, ixs := range byBin {
			if len(ixs) == 0 {
				continue
			}
			switch {
			case minCnt == -1 || local[bin] < minCnt:
				minCnt = local[bin]
				bestBins = bestBins[:0]
				bestBins = append(bestBins, bin)
			case local[bin] == minCnt:
				bestBins = append(bestBins, bin)
			}
		}

		bin := bestBins[rnd.IntN(len(bestBins))]

		ixs := byBin[bin]
		j := rnd.IntN(len(ixs))
		chosen[ixs[j]] = true
		kept++

		ixs[j] = ixs[len(ixs)-1]
		byBin[bin] = ixs[:len(ixs)-1]
		local[bin]++
	}

	out := make([]shim.Position, 0, kept)
	for i, p := range positions {
		if chosen[i] {
			out = append(out, p)
		}
	}

	return out
}
