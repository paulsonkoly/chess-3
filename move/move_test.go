package move_test

import (
	"testing"

	. "github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/move"
	"github.com/stretchr/testify/assert"
)

func TestMoveString(t *testing.T) {
	tests := [...]struct {
		name string
		move move.Move
		want string
	}{
		{"null move", 0, "0000"},
		{"e2e4", move.From(E2) | move.To(E4), "e2e4"},
		{"promotion", move.From(E7) | move.To(E8) | move.Promo(Queen), "e7e8q"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.move.String())
		})
	}
}
