package server

import (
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
