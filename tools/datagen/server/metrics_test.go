package server

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/paulsonkoly/chess-3/tools/datagen/shim"
)

// TestMetricsEpdWriterCounts drives epdWriter through a small script and pins
// the counter deltas: received counts every position in every batch, written
// counts only the accepted ones (the out of range bin 5 is received but never
// written), and the per bucket gauges mirror the acceptance counters.
func TestMetricsEpdWriterCounts(t *testing.T) {
	epdPath := filepath.Join(t.TempDir(), "data.epd")
	out, err := os.Create(epdPath)
	require.NoError(t, err)

	names := []string{"phase", "outcome"}
	counters := [][]int{make([]int, 2), make([]int, 3)}
	input := make(chan *shim.Positions)
	output := make(chan *shim.Buckets)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- epdWriter(ctx, out, names, counters, 0, 0, input, output) }()

	beforeReceived := testutil.ToFloat64(positionsReceived)
	beforeWritten := testutil.ToFloat64(positionsWritten)
	beforeP0 := testutil.ToFloat64(bucketGauge("phase", 0))
	beforeP1 := testutil.ToFloat64(bucketGauge("phase", 1))
	beforeO0 := testutil.ToFloat64(bucketGauge("outcome", 0))
	beforeO1 := testutil.ToFloat64(bucketGauge("outcome", 1))
	beforeO2 := testutil.ToFloat64(bucketGauge("outcome", 2))
	beforeRP0 := testutil.ToFloat64(bucketReceivedCounter("phase", 0))
	beforeRP1 := testutil.ToFloat64(bucketReceivedCounter("phase", 1))
	beforeRO0 := testutil.ToFloat64(bucketReceivedCounter("outcome", 0))
	beforeRO1 := testutil.ToFloat64(bucketReceivedCounter("outcome", 1))
	beforeRO2 := testutil.ToFloat64(bucketReceivedCounter("outcome", 2))

	input <- &shim.Positions{Positions: []shim.Position{
		{FEN: "a", WDL: shim.Draw, Buckets: []int{0, 0}},
		{FEN: "b", WDL: shim.Draw, Buckets: []int{1, 0}},
		{FEN: "c", WDL: shim.Draw, Buckets: []int{0, 1}},
		{FEN: "x", WDL: shim.Draw, Buckets: []int{5, 0}},
	}}
	<-output

	assert.Equal(t, float64(4), testutil.ToFloat64(positionsReceived)-beforeReceived)
	assert.Equal(t, float64(1), testutil.ToFloat64(positionsWritten)-beforeWritten)
	assert.Equal(t, float64(1), testutil.ToFloat64(bucketGauge("phase", 0))-beforeP0)
	assert.Equal(t, float64(0), testutil.ToFloat64(bucketGauge("phase", 1))-beforeP1)
	assert.Equal(t, float64(1), testutil.ToFloat64(bucketGauge("outcome", 0))-beforeO0)
	assert.Equal(t, float64(0), testutil.ToFloat64(bucketGauge("outcome", 1))-beforeO1)
	assert.Equal(t, float64(0), testutil.ToFloat64(bucketGauge("outcome", 2))-beforeO2)
	assert.Equal(t, float64(2), testutil.ToFloat64(bucketReceivedCounter("phase", 0))-beforeRP0)
	assert.Equal(t, float64(1), testutil.ToFloat64(bucketReceivedCounter("phase", 1))-beforeRP1)
	assert.Equal(t, float64(2), testutil.ToFloat64(bucketReceivedCounter("outcome", 0))-beforeRO0)
	assert.Equal(t, float64(1), testutil.ToFloat64(bucketReceivedCounter("outcome", 1))-beforeRO1)
	assert.Equal(t, float64(0), testutil.ToFloat64(bucketReceivedCounter("outcome", 2))-beforeRO2)

	input <- &shim.Positions{Positions: []shim.Position{
		{FEN: "d", WDL: shim.Draw, Buckets: []int{1, 1}},
		{FEN: "e", WDL: shim.Draw, Buckets: []int{0, 0}},
	}}
	<-output

	assert.Equal(t, float64(6), testutil.ToFloat64(positionsReceived)-beforeReceived)
	assert.Equal(t, float64(2), testutil.ToFloat64(positionsWritten)-beforeWritten)
	assert.Equal(t, float64(1), testutil.ToFloat64(bucketGauge("phase", 1))-beforeP1)
	assert.Equal(t, float64(1), testutil.ToFloat64(bucketGauge("outcome", 1))-beforeO1)

	cancel()
	require.NoError(t, <-done)
}

func TestMetricsBucketsInit(t *testing.T) {
	before := testutil.CollectAndCount(bucketPositions)

	bucketsInit([]string{"init_test"}, [][]int{make([]int, 4)})

	assert.GreaterOrEqual(t, testutil.CollectAndCount(bucketPositions), before+4)
	for i := range 4 {
		require.NotNil(t, bucketGauge("init_test", i))
	}
}
