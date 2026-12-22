package server

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
)

// TestMetricsEpdWriterCounts drives epdWriter through a small script and pins
// the counter deltas: received counts every position in every batch, written
// counts only the accepted ones (the out of range bin 5 is received but never
// written), and the per bucket gauges mirror the acceptance counters.
func TestMetricsEpdWriterCounts(t *testing.T) {
	epdPath := filepath.Join(t.TempDir(), "data.epd")
	out, err := os.Create(epdPath)
	require.NoError(t, err)

	counters := make([]int, 3)
	input := make(chan *shim.Positions)
	output := make(chan *shim.Buckets)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- epdWriter(ctx, out, counters, 0, 0, input, output) }()

	beforeReceived := testutil.ToFloat64(positionsReceived)
	beforeWritten := testutil.ToFloat64(positionsWritten)
	beforeB0 := testutil.ToFloat64(bucketGauge(0))
	beforeB1 := testutil.ToFloat64(bucketGauge(1))
	beforeB2 := testutil.ToFloat64(bucketGauge(2))
	beforeR0 := testutil.ToFloat64(bucketReceivedCounter(0))
	beforeR1 := testutil.ToFloat64(bucketReceivedCounter(1))
	beforeR2 := testutil.ToFloat64(bucketReceivedCounter(2))

	input <- &shim.Positions{Positions: []shim.Position{
		{FEN: "a", WDL: shim.Draw, BinIx: 0},
		{FEN: "b", WDL: shim.Draw, BinIx: 1},
		{FEN: "c", WDL: shim.Draw, BinIx: 1},
		{FEN: "x", WDL: shim.Draw, BinIx: 5},
	}}
	<-output

	assert.Equal(t, float64(4), testutil.ToFloat64(positionsReceived)-beforeReceived)
	assert.Equal(t, float64(2), testutil.ToFloat64(positionsWritten)-beforeWritten)
	assert.Equal(t, float64(1), testutil.ToFloat64(bucketGauge(0))-beforeB0)
	assert.Equal(t, float64(1), testutil.ToFloat64(bucketGauge(1))-beforeB1)
	assert.Equal(t, float64(0), testutil.ToFloat64(bucketGauge(2))-beforeB2)
	assert.Equal(t, float64(1), testutil.ToFloat64(bucketReceivedCounter(0))-beforeR0)
	assert.Equal(t, float64(2), testutil.ToFloat64(bucketReceivedCounter(1))-beforeR1)
	assert.Equal(t, float64(0), testutil.ToFloat64(bucketReceivedCounter(2))-beforeR2)

	// bin 1 is at the max: received but rejected
	input <- &shim.Positions{Positions: []shim.Position{{FEN: "d", WDL: shim.Draw, BinIx: 1}}}
	<-output

	assert.Equal(t, float64(5), testutil.ToFloat64(positionsReceived)-beforeReceived)
	assert.Equal(t, float64(2), testutil.ToFloat64(positionsWritten)-beforeWritten)
	assert.Equal(t, float64(1), testutil.ToFloat64(bucketGauge(1))-beforeB1)

	cancel()
	require.NoError(t, <-done)
}

// TestMetricsBucketsInit pins that bucketsInit publishes a gauge series for
// every bucket, so an empty database is still visible on the first scrape.
func TestMetricsBucketsInit(t *testing.T) {
	before := testutil.CollectAndCount(bucketPositions)

	bucketsInit(4)

	assert.GreaterOrEqual(t, testutil.CollectAndCount(bucketPositions), before+1)
	for i := range 4 {
		require.NotNil(t, bucketGauge(i))
	}
}
