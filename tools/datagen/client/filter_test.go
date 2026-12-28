package client

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"

	"github.com/paulsonkoly/chess-3/board"
	. "github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/move"
)

func TestFilteredPrecedence(t *testing.T) {
	tests := []struct {
		name  string
		cfg   ClientConfig
		fen   string
		bm    move.Move
		score Score
		want  prometheus.Counter
		skip  bool
	}{
		{
			name: "noisy takes precedence over mate and check",
			cfg: ClientConfig{
				FilterNoisy:   true,
				FilterMate:    true,
				FilterInCheck: true,
			},
			// White is in check from the rook on e8 and the knight on c3 can
			// capture the pawn on d5.
			fen:   "4r2k/8/8/3p4/8/2N5/8/4K3 w - - 0 1",
			bm:    move.From(C3) | move.To(D5),
			score: Inf - 1,
			want:  filteredNoisy,
			skip:  true,
		},
		{
			name: "mate takes precedence over check",
			cfg: ClientConfig{
				FilterNoisy:   true,
				FilterMate:    true,
				FilterInCheck: true,
			},
			fen:   "4r2k/8/8/3p4/8/2N5/8/4K3 w - - 0 1",
			bm:    move.From(E1) | move.To(D1),
			score: Inf - 1,
			want:  filteredMate,
			skip:  true,
		},
		{
			name: "in check",
			cfg: ClientConfig{
				FilterNoisy:   true,
				FilterMate:    true,
				FilterInCheck: true,
			},
			fen:   "4r2k/8/8/3p4/8/2N5/8/4K3 w - - 0 1",
			bm:    move.From(E1) | move.To(D1),
			score: 0,
			want:  filteredInCheck,
			skip:  true,
		},
		{
			name: "noisy capture",
			cfg: ClientConfig{
				FilterNoisy:   true,
				FilterMate:    true,
				FilterInCheck: true,
			},
			// White is not in check and the knight on c3 can capture the pawn
			// on d5.
			fen:   "4k3/8/8/3p4/8/2N5/8/4K3 w - - 0 1",
			bm:    move.From(C3) | move.To(D5),
			score: 0,
			want:  filteredNoisy,
			skip:  true,
		},
		{
			name: "noisy promotion",
			cfg: ClientConfig{
				FilterNoisy:   true,
				FilterMate:    true,
				FilterInCheck: true,
			},
			// White can promote the pawn on a7.
			fen:   "4k3/P7/8/8/8/8/8/4K3 w - - 0 1",
			bm:    move.From(A7) | move.To(A8) | move.Promo(Queen),
			score: 0,
			want:  filteredNoisy,
			skip:  true,
		},
		{
			name: "quiet position is kept",
			cfg: ClientConfig{
				FilterNoisy:   true,
				FilterMate:    true,
				FilterInCheck: true,
			},
			fen:   "4k3/8/8/3p4/8/2N5/8/4K3 w - - 0 1",
			bm:    move.From(E1) | move.To(D1),
			score: 0,
			want:  nil,
			skip:  false,
		},
		{
			name:  "all filters disabled",
			cfg:   ClientConfig{},
			fen:   "4r2k/8/8/3p4/8/2N5/8/4K3 w - - 0 1",
			bm:    move.From(C3) | move.To(D5),
			score: Inf - 1,
			want:  nil,
			skip:  false,
		},
		{
			name:  "null move is not noisy",
			cfg:   ClientConfig{FilterNoisy: true},
			fen:   "4k3/8/8/8/8/8/8/R3K3 w - - 0 1",
			bm:    0,
			score: 0,
			want:  nil,
			skip:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gg := &GameGen{config: &tt.cfg}
			got, skip := gg.filtered(Must(board.FromFEN(tt.fen)), tt.bm, tt.score)
			assert.Equal(t, tt.skip, skip)
			assert.Equal(t, tt.want, got)
		})
	}
}
