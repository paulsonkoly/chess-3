package server

import (
	"context"
	"testing"

	"github.com/paulsonkoly/chess-3/tools/datagen2/shim"
	"github.com/stretchr/testify/assert"
)

func validGameConfig() shim.GameConfig {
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

		SamplePerGame: 15,
	}
}

// TestEpdWriter feeds batches into the channel pair and pins the counting
// behaviour: per bin increments accumulate across batches and out of range bin
// indices from a misconfigured client are skipped instead of crashing.
func TestEpdWriter(t *testing.T) {
	counters := make([]int, 3)
	input := make(chan *shim.Positions)
	output := make(chan *shim.Buckets)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- epdWriter(ctx, counters, input, output) }()

	input <- &shim.Positions{Positions: []shim.Position{{BinIx: 1}, {BinIx: 1}, {BinIx: 5}}}
	assert.Equal(t, []int32{0, 2, 0}, (<-output).Count)

	input <- &shim.Positions{Positions: []shim.Position{{BinIx: 0}}}
	assert.Equal(t, []int32{1, 2, 0}, (<-output).Count)

	cancel()
	assert.NoError(t, <-done, "epdWriter must exit cleanly on cancellation")
}

func TestValidate(t *testing.T) {
	good := func() *ServerConfig {
		return &ServerConfig{
			GameConfig: validGameConfig(),
		}
	}

	t.Run("defaults", func(t *testing.T) {
		assert.NoError(t, good().validate())
	})

	t.Run("soft nodes", func(t *testing.T) {
		cfg := good()
		cfg.SoftNodes = 0
		assert.Error(t, cfg.validate())

		cfg = good()
		cfg.HardNodes = 100
		cfg.SoftNodes = 200
		assert.Error(t, cfg.validate(), "soft nodes above hard nodes")
	})

	t.Run("draw adjudication", func(t *testing.T) {
		cfg := good()
		cfg.Draw = true
		cfg.DrawCount = 0
		assert.Error(t, cfg.validate())

		cfg = good()
		cfg.Draw = true
		cfg.DrawAfter = -1
		assert.Error(t, cfg.validate())

		cfg = good()
		cfg.Draw = true
		cfg.DrawMargin = -1
		assert.Error(t, cfg.validate())

		// disabled draw adjudication skips its checks
		cfg = good()
		cfg.Draw = false
		cfg.DrawCount = 0
		assert.NoError(t, cfg.validate())
	})

	t.Run("win adjudication", func(t *testing.T) {
		cfg := good()
		cfg.Win = true
		cfg.WinCount = 0
		assert.Error(t, cfg.validate())

		cfg = good()
		cfg.Win = true
		cfg.WinAfter = -1
		assert.Error(t, cfg.validate())

		cfg = good()
		cfg.Win = true
		cfg.WinMargin = -1
		assert.Error(t, cfg.validate())

		cfg = good()
		cfg.Win = false
		cfg.WinCount = 0
		assert.NoError(t, cfg.validate())
	})

	t.Run("opening margin", func(t *testing.T) {
		cfg := good()
		cfg.OpeningMargin = -2
		assert.Error(t, cfg.validate(), "negative margins other than -1 can never match a score")

		cfg = good()
		cfg.OpeningMargin = -1
		assert.NoError(t, cfg.validate())
	})

	t.Run("sample per game", func(t *testing.T) {
		cfg := good()
		cfg.SamplePerGame = -1
		assert.Error(t, cfg.validate())
	})
}
