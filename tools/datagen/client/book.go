package client

import (
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/paulsonkoly/chess-3/board"
)

// Book is an epd opening book of endgame positions, one fen per line.
type Book struct {
	fens []string
}

// LoadBook reads and validates every position in the book. Malformed lines are
// skipped with a warning, and an empty book is an error.
func LoadBook(path string) (*Book, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var fens []string
	var scratch board.Board
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)

		// tolerate an epd style "; ops" suffix after the fen fields
		if ix := strings.IndexByte(line, ';'); ix >= 0 {
			line = strings.TrimSpace(line[:ix])
		}

		if line == "" {
			continue
		}

		if err := board.ParseFEN(&scratch, []byte(line)); err != nil {
			slog.Warn("skipping invalid opening book line", "path", path, "line", i+1, "error", err)
			continue
		}

		fens = append(fens, line)
	}

	if len(fens) == 0 {
		return nil, fmt.Errorf("opening book %s has no valid positions", path)
	}

	slog.Info("opening book loaded", "path", path, "positions", len(fens))

	return &Book{fens: fens}, nil
}

func (b *Book) Size() int {
	return len(b.fens)
}

func (b *Book) fen(rnd *rand.Rand) string {
	return b.fens[rnd.IntN(len(b.fens))]
}
