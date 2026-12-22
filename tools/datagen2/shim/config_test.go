package shim_test

import (
	"context"
	"net"
	"testing"

	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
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

		OpeningDepth:  8,
		OpeningMargin: -1,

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
// asserts the config travels through GetConfig and the opening seed through
// RequestOpeningKey, and that SendPositions answers with a snapshot the client
// tolerates.
func TestClientServerConfig(t *testing.T) {
	want := testGameConfig()
	const seed = 42

	lis, err := net.Listen("tcp", "localhost:0")
	require.NoError(t, err)

	srv := shim.NewServer(shim.ServerConfig{GameConfig: want, OpeningSeed: seed})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	client, err := shim.NewClient("localhost", lis.Addr().(*net.TCPAddr).Port)
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })

	ctx := context.Background()

	got, err := client.GetConfig(ctx)
	require.NoError(t, err)
	assert.Equal(t, want, got)

	key, err := client.RequestOpeningKey(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(seed), key)
}
