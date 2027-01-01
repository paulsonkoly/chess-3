package client

import (
	"fmt"
	"math/rand/v2"
	"sync"

	"github.com/paulsonkoly/chess-3/tools/datagen/shim"
)

type Buckets struct {
	sync.RWMutex
	counters [][]int
}

var buckets Buckets

func (b *Buckets) Snapshot() [][]int {
	b.RLock()
	defer b.RUnlock()

	out := make([][]int, len(b.counters))
	for i, c := range b.counters {
		row := make([]int, len(c))
		copy(row, c)
		out[i] = row
	}
	return out
}

func (b *Buckets) Update(snap shim.Buckets) error {
	b.Lock()
	defer b.Unlock()

	if snap.Len() == 0 {
		return nil
	}

	if snap.Len() != len(b.counters) {
		return fmt.Errorf("buckets: server snapshot size %d does not match %d", snap.Len(), len(b.counters))
	}

	for i := range b.counters {
		if snap.Dim(i) != len(b.counters[i]) {
			return fmt.Errorf(
				"buckets: server snapshot sampler %d size %d does not match %d",
				i,
				snap.Dim(i),
				len(b.counters[i]),
			)
		}
	}

	for i := range b.counters {
		for j := range b.counters[i] {
			b.counters[i][j] = snap.At(i, j)
		}
	}

	return nil
}

func selectPositions(positions []shim.Position, counters [][]int, keep int, rnd *rand.Rand) []shim.Position {
	if keep <= 0 || len(positions) <= keep {
		return positions
	}

	chosen := make([]bool, len(positions))
	for range keep {
		best := -1
		bestScore := 0
		ties := 0
		for i, p := range positions {
			if chosen[i] {
				continue
			}
			score := 0
			for d, b := range p.Buckets {
				score += counters[d][b]
			}
			switch {
			case best < 0 || score < bestScore:
				best = i
				bestScore = score
				ties = 1
			case score == bestScore:
				ties++
				if rnd.IntN(ties) == 0 {
					best = i
				}
			}
		}

		chosen[best] = true
		for d, b := range positions[best].Buckets {
			counters[d][b]++
		}
	}

	out := make([]shim.Position, 0, keep)
	for i, p := range positions {
		if chosen[i] {
			out = append(out, p)
		}
	}
	return out
}
