package tuning_test

import (
	"slices"
	"testing"

	"github.com/paulsonkoly/chess-3/tools/tuner/tuning"
	"github.com/stretchr/testify/assert"
)

func TestRange(t *testing.T) {
	t.Run("upto 0 range", func(t *testing.T) {
		r := tuning.RangeUpTo(0)
		assert.Zero(t, r.Len())
	})

	t.Run("upto 1 range", func(t *testing.T) {
		r := tuning.RangeUpTo(1)
		assert.Equal(t, 1, r.Len())
	})
}

func R(a, b int) tuning.Range { return tuning.Range{Start: a, End: b} }

func TestSlices(t *testing.T) {
	t.Run("3..10", func(t *testing.T) {
		r := tuning.Range{Start: 3, End: 10}
		yielded := slices.Collect(r.Slices(3))

		assert.Equal(t, []tuning.Range{R(3, 6), R(6, 9), R(9, 10)}, yielded)
	})
}
