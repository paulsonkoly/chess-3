package client_test

import (
	"math/rand/v2"
	"testing"

	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/tools/datagen2/client"
	"github.com/paulsonkoly/chess-3/transp"
	"github.com/stretchr/testify/assert"
)

func TestOpening(t *testing.T) {
	s := search.New(1 * transp.MegaBytes)
	rnd := rand.New(rand.NewPCG(1, 2))
	config := client.ClientConfig{
		OpeningDepth:  8,
		OpeningMargin: -1,
		SoftNodes:     15_000,
		HardNodes:     8_000_000,
	}
	og := client.NewOpeningGen(&config, s, rnd)

	b := og.Opening()
	// TODO sane assertion
	assert.NoError(t, b.Valid())
}
