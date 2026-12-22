package client

import (
	"context"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/tools/datagen2/sampling"
	"github.com/paulsonkoly/chess-3/transp"
)

func TestProbeServerDefaults2(t *testing.T) {
	config := ClientConfig{
		SoftNodes: 15_000, HardNodes: 8_000_000,
		Draw: true, DrawAfter: 40, DrawMargin: 20, DrawCount: 4,
		Win: true, WinAfter: 40, WinMargin: 600, WinCount: 4,
		OpeningDepth: 8, OpeningMargin: -1,
		FilterNoisy: true, FilterMate: true, FilterInCheck: true,
		SamplePerGame: 15,
		SamplePhase:   true, SampleOutcome: true,
	}
	s := search.New(1 * transp.MegaBytes)
	og := NewOpeningGen(&config, s, rand.New(rand.NewPCG(1, 2)))
	gg := NewGameGen(s, &config, nil, sampling.NewCombined(sampling.Phase{}, sampling.Outcome{}))
	counters := make([]int, 12)

	for g := range 3 {
		start := og.Opening(context.Background())

		fmt.Printf("g%d entry: pos=%d/%d rec=%d/%d rev=%d/%d\n",
			g, len(gg.positions), cap(gg.positions), len(gg.recordedAt), cap(gg.recordedAt), len(gg.reversals), cap(gg.reversals))

		positions := gg.Game(context.Background(), start)
		fmt.Printf("g%d after: pos=%d rec=%d rev=%d returned=%d\n",
			g, len(gg.positions), len(gg.recordedAt), len(gg.reversals), len(positions))
		selectPositions(positions, counters, 15, rand.New(rand.NewPCG(uint64(g), 3)))
	}
}
