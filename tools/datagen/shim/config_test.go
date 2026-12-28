package shim_test

import (
	"context"
	"net"
	"testing"

	"github.com/paulsonkoly/chess-3/tools/datagen/shim"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testGameConfig() shim.GameConfig {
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

		OpeningDepth:     8,
		OpeningMargin:    -1,
		OpeningAlternate: true,

		FilterNoisy:   true,
		FilterMate:    true,
		FilterInCheck: false,

		SamplePerGame: 15,

		TBCorrect: true,

		SamplePhase:     true,
		SampleOutcome:   true,
		SampleImbalance: false,
	}
}

// TestGameConfigProtoRoundTrip pins the shim <-> proto transition: every field
// survives both directions.
func TestGameConfigProtoRoundTrip(t *testing.T) {
	want := testGameConfig()

	got := shim.GameConfigFromProto(want.Proto())

	assert.Equal(t, want, got)
}

// TestClientServerConfig runs a real in-process grpc server and client pair and
// asserts the config travels through GetConfig, the opening seed through
// RequestOpeningKey, and SendPositions round-trips through the channel pair
// with the counters accumulating across batches.
func TestClientServerConfig(t *testing.T) {
	want := testGameConfig()
	const seed = uint64(42)

	positionsIn := make(chan *shim.Positions)
	bucketsOut := make(chan *shim.Buckets)

	lis, err := net.Listen("tcp", "localhost:0")
	require.NoError(t, err)

	srv := shim.NewServer(shim.ServerConfig{
		GameConfig:  want,
		OpeningSeed: seed,
		Positions:   positionsIn,
		Buckets:     bucketsOut,
	})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	counters := make([]int32, 3)
	go func() {
		for batch := range positionsIn {
			for _, p := range batch.Positions {
				counters[p.BinIx]++
			}
			bucketsOut <- &shim.Buckets{Count: counters}
		}
	}()

	client, err := shim.NewClient("localhost", lis.Addr().(*net.TCPAddr).Port)
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })

	ctx := context.Background()

	got, err := client.GetConfig(ctx)
	require.NoError(t, err)
	assert.Equal(t, want, got)

	key, err := client.RequestOpeningKey(ctx)
	require.NoError(t, err)
	assert.Equal(t, seed, key)

	first := shim.Positions{Positions: []shim.Position{{BinIx: 1}, {BinIx: 1}, {BinIx: 2}}}
	snap, err := client.SendPositions(ctx, first)
	require.NoError(t, err)
	assert.Equal(t, []int32{0, 2, 1}, snap.Count)

	second := shim.Positions{Positions: []shim.Position{{BinIx: 0}}}
	snap, err = client.SendPositions(ctx, second)
	require.NoError(t, err)
	assert.Equal(t, []int32{1, 2, 1}, snap.Count, "counters must accumulate across batches")
}
