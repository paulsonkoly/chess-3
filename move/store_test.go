package move_test

import (
	"testing"

	"github.com/paulsonkoly/chess-3/move"
	"github.com/stretchr/testify/assert"
)

func TestStore(t *testing.T) {
	ms := move.NewStore()
	assert.Empty(t, ms.Frame())

	m := move.Move(123)

	ms.Push()
	ms.Alloc(m)

	assert.Equal(t, []move.Weighted{{Move: m}}, ms.Frame())

	ms.Pop()

	assert.Empty(t, ms.Frame())

	ms.Push()
	ms.Alloc(m)
	ms.Clear()

	assert.Empty(t, ms.Frame())
}

func TestStoreNestedFrames(t *testing.T) {
	ms := move.NewStore()
	assert.Empty(t, ms.Frame())

	m1 := move.Move(123)
	m2 := move.Move(0xabc)

	ms.Push()
	ms.Alloc(m1)

	assert.Equal(t, []move.Weighted{{Move: m1}}, ms.Frame())

	ms.Push()
	ms.Alloc(m2)

	assert.Equal(t, []move.Weighted{{Move: m2}}, ms.Frame())

	ms.Pop()

	assert.Equal(t, []move.Weighted{{Move: m1}}, ms.Frame())

	ms.Pop()

	assert.Empty(t, ms.Frame())
}

func TestClearNestedFrames(t *testing.T) {
	ms := move.NewStore()
	assert.Empty(t, ms.Frame())

	m1 := move.Move(123)
	m2 := move.Move(0xabc)

	ms.Push()
	ms.Alloc(m1)

	assert.Equal(t, []move.Weighted{{Move: m1}}, ms.Frame())

	ms.Push()
	ms.Alloc(m2)

	assert.Equal(t, []move.Weighted{{Move: m2}}, ms.Frame())

	ms.Clear()

	assert.Empty(t, ms.Frame())
}

func TestPopEmpty(t *testing.T) {
	ms := move.NewStore()

	assert.NotPanics(t, func() { ms.Pop() })
	assert.Empty(t, ms.Frame())
}
