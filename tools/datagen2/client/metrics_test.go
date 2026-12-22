package client

import (
	"context"
	"math/rand/v2"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/tools/datagen2/sampling"
	"github.com/paulsonkoly/chess-3/transp"
)

// TestMetricsFilteredCounts plays one deterministic game with every filter
// enabled and pins the exact per-filter counter deltas. A position matching
// several filters is counted under the first matching one, so the pinned
// numbers also lock the filter precedence order.
func TestMetricsFilteredCounts(t *testing.T) {
	beforeNoisy := testutil.ToFloat64(filteredNoisy)
	beforeMate := testutil.ToFloat64(filteredMate)
	beforeInCheck := testutil.ToFloat64(filteredInCheck)

	config := ClientConfig{
		SoftNodes: 2_000, HardNodes: 8_000_000,
		OpeningDepth: 8, OpeningMargin: -1,
		FilterNoisy: true, FilterMate: true, FilterInCheck: true,
	}
	s := search.New(1 * transp.MegaBytes)
	og := NewOpeningGen(&config, s, rand.New(rand.NewPCG(7, 0)), nil)
	start := og.Opening(t.Context())
	gg := NewGameGen(s, &config, nil, sampling.NewCombined())

	positions := gg.Game(context.Background(), start)

	assert.Equal(t, 100, len(positions))
	assert.Equal(t, float64(27), testutil.ToFloat64(filteredNoisy)-beforeNoisy)
	assert.Equal(t, float64(12), testutil.ToFloat64(filteredMate)-beforeMate)
	assert.Equal(t, float64(15), testutil.ToFloat64(filteredInCheck)-beforeInCheck)
}

// TestMetricsFilteredDisabled pins that no filter counter moves when the
// filters are all off.
func TestMetricsFilteredDisabled(t *testing.T) {
	beforeNoisy := testutil.ToFloat64(filteredNoisy)
	beforeMate := testutil.ToFloat64(filteredMate)
	beforeInCheck := testutil.ToFloat64(filteredInCheck)

	config := ClientConfig{
		SoftNodes: 2_000, HardNodes: 8_000_000,
		OpeningDepth: 8, OpeningMargin: -1,
	}
	s := search.New(1 * transp.MegaBytes)
	og := NewOpeningGen(&config, s, rand.New(rand.NewPCG(7, 0)), nil)
	start := og.Opening(t.Context())
	gg := NewGameGen(s, &config, nil, sampling.NewCombined())

	positions := gg.Game(context.Background(), start)

	require.NotEmpty(t, positions)
	assert.Equal(t, float64(0), testutil.ToFloat64(filteredNoisy)-beforeNoisy)
	assert.Equal(t, float64(0), testutil.ToFloat64(filteredMate)-beforeMate)
	assert.Equal(t, float64(0), testutil.ToFloat64(filteredInCheck)-beforeInCheck)
}
