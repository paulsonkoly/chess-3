package uci

import (
	"bytes"
	"strings"
	"testing"

	"github.com/paulsonkoly/chess-3/board"
	. "github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/move"
	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/transp"
	"github.com/stretchr/testify/assert"
)

type MockSearch struct {
	Cleared bool
	TTSize  int
	Options search.Options
	move    move.Move
	score   Score
}

func (ms *MockSearch) Clear() {
	ms.Cleared = true
}

func (ms *MockSearch) ResizeTT(size int) {
	ms.TTSize = size
}

func (ms *MockSearch) Go(_ *board.Board, opts ...search.Option) (Score, move.Move, move.Move) {
	for _, opt := range opts {
		opt(&ms.Options)
	}

	return ms.score, ms.move, 0
}

func (ms *MockSearch) MockScore(score Score) {
	ms.score = score
}

func (ms *MockSearch) MockMove(move move.Move) {
	ms.move = move
}

func TestUCI(t *testing.T) {
	inputs := "uci"

	outputs := &bytes.Buffer{}
	errors := &bytes.Buffer{}
	d := NewDriver(WithInput(strings.NewReader(inputs)),
		WithOutput(outputs),
		WithError(errors),
		WithSearch(&MockSearch{}))

	d.Run()

	assert.Empty(t, errors)
	assert.Contains(t, outputs.String(), "id name chess-3")
	assert.Contains(t, outputs.String(), "id author Paul Sonkoly")
}

func TestIsReady(t *testing.T) {
	tests := []struct {
		name   string
		inputs string
	}{
		{"isready", "uci\nisready\n"},
		{"whitespace at front", "uci\n  \tisready\n"},
		{"whitespace at the back", "uci\nisready \t \n"},
		{"whitespaces everywhere", "uci \n \t isready \n \t \n"},
		{"extra token", "uci \n \t isready quit\n \t \n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outputs := &bytes.Buffer{}
			errors := &bytes.Buffer{}
			search := &MockSearch{}

			d := NewDriver(
				WithInput(strings.NewReader(tt.inputs)),
				WithOutput(outputs),
				WithError(errors),
				WithSearch(search),
			)

			d.Run()

			assert.Empty(t, errors)
			assert.Contains(t, outputs.String(), "readyok")
		})
	}
}

func TestUCINewGame(t *testing.T) {
	inputs := `uci

ucinewgame
`

	outputs := &bytes.Buffer{}
	errors := &bytes.Buffer{}
	search := &MockSearch{}

	d := NewDriver(WithInput(strings.NewReader(inputs)),
		WithOutput(outputs),
		WithError(errors),
		WithSearch(search))

	d.Run()

	assert.Empty(t, errors)
	assert.True(t, search.Cleared)
}

func TestHashSettings(t *testing.T) {
	tests := []struct {
		name      string
		inputs    string
		want      int
		wantError string
	}{
		{"set hash to 16 Mb", "setoption name Hash value 16", 16 * transp.MegaBytes, ""},
		{"weird case", "setoption name haSh value 16", 16 * transp.MegaBytes, ""},
		{"dangling tokens", "setoption name Hash value 17 extra", 17 * transp.MegaBytes, ""},
		{"arguments missing", "setoption name Hash", 0, "argument missing"},
		{"hash at minimum", "setoption name Hash value 1", 1 * transp.MegaBytes, ""},
		{"hash at maximum", "setoption name Hash value 1024", 1024 * transp.MegaBytes, ""},
		{"hash below minimum", "setoption name Hash value 0", 0, ""},
		{"hash above maximum", "setoption name Hash value 2048", 0, ""},
		{"invalid hash value", "setoption name Hash value invalid", 0, ""},
		{"malformed setoption - missing value", "setoption name Hash", 0, "argument missing"},
		{"malformed setoption - wrong structure", "setoption whops Hash value 16", 0, ""},
		{"unknown option name", "setoption name Unknown value 100", 0, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outputs := &bytes.Buffer{}
			errors := &bytes.Buffer{}
			search := &MockSearch{}

			prelude := "uci\n"

			inputs := prelude + tt.inputs

			d := NewDriver(
				WithInput(strings.NewReader(inputs)),
				WithOutput(outputs),
				WithError(errors),
				WithSearch(search),
			)

			d.Run()

			if tt.wantError != "" {
				assert.Contains(t, errors.String(), tt.wantError)
			} else {
				assert.Empty(t, errors)
				assert.Equal(t, tt.want, search.TTSize)
			}
		})
	}
}

func TestPonderSettings(t *testing.T) {
	tests := []struct {
		name      string
		inputs    string
		want      bool
		wantError string
	}{
		{"default false", "", false, ""},
		{"set ponder true", "setoption name Ponder value True", true, ""},
		{"weird case", "setoption name pOnDeR value tRue", true, ""},
		{"missing argument", "setoption name", true, "argument missing"},
		{"wrong argument", "setoption name Ponder value 1", false, "wrong argument"},
		{"extra argument", "setoption name Ponder value true false", true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outputs := &bytes.Buffer{}
			errors := &bytes.Buffer{}
			search := &MockSearch{}

			prelude := "uci\n"

			inputs := prelude + tt.inputs

			d := NewDriver(
				WithInput(strings.NewReader(inputs)),
				WithOutput(outputs),
				WithError(errors),
				WithSearch(search),
			)

			d.Run()

			if tt.wantError != "" {
				assert.Contains(t, errors.String(), tt.wantError)
			} else {
				assert.Empty(t, errors)
				assert.Equal(t, tt.want, d.ponder)
			}
		})
	}
}

func TestInitialFen(t *testing.T) {
	inputs := `uci

fen
`

	outputs := &bytes.Buffer{}
	errors := &bytes.Buffer{}

	d := NewDriver(WithInput(strings.NewReader(inputs)),
		WithOutput(outputs),
		WithError(errors),
		WithSearch(&MockSearch{}))

	d.Run()

	assert.Empty(t, errors)
	assert.Contains(t, outputs.String(), "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
}

func TestSettingFen(t *testing.T) {
	inputs := `uci

position fen 4k3/8/2K5/8/8/8/8/8 w - - 0 1 moves c6c5
fen
`

	outputs := &bytes.Buffer{}
	errors := &bytes.Buffer{}

	d := NewDriver(WithInput(strings.NewReader(inputs)),
		WithOutput(outputs),
		WithError(errors),
		WithSearch(&MockSearch{}))

	d.Run()

	assert.Empty(t, errors)
	assert.Contains(t, outputs.String(), "4k3/8/8/2K5/8/8/8/8 b - - 1 1")
}

func TestStartPos(t *testing.T) {
	inputs := `uci

position fen 4k3/8/2K5/8/8/8/8/8 w - - 0 1 moves c6c5
position startpos
fen
`

	outputs := &bytes.Buffer{}
	errors := &bytes.Buffer{}

	d := NewDriver(WithInput(strings.NewReader(inputs)),
		WithOutput(outputs),
		WithError(errors),
		WithSearch(&MockSearch{}))

	d.Run()

	assert.Empty(t, errors)
	assert.Contains(t, outputs.String(), "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
}

func TestGoTime(t *testing.T) {
	tests := []struct {
		name      string
		inputs    string
		wantError string
	}{
		{"go wtime/winc/btime/binc", "go wtime 1000 winc 300 btime 900 binc 200", ""},
		{"go wtime time missing", "go wtime", "argument missing"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outputs := &bytes.Buffer{}
			errors := &bytes.Buffer{}
			search := &MockSearch{}

			search.MockMove(move.From(E2) | move.To(E4))
			search.MockScore(-123)

			prelude := "uci\n"

			inputs := prelude + tt.inputs

			d := NewDriver(
				WithInput(strings.NewReader(inputs)),
				WithOutput(outputs),
				WithError(errors),
				WithSearch(search),
			)

			d.Run()

			if tt.wantError != "" {
				assert.NotContains(t, outputs.String(), "bestmove")
				assert.Contains(t, errors.String(), tt.wantError)
			} else {
				assert.Empty(t, errors)
				assert.Contains(t, outputs.String(), "bestmove e2e4")
			}
		})
	}
}

func TestGoDepth(t *testing.T) {
	inputs := `uci
go depth 5
`

	outputs := &bytes.Buffer{}
	errors := &bytes.Buffer{}

	search := &MockSearch{}

	d := NewDriver(
		WithInput(strings.NewReader(inputs)),
		WithOutput(outputs),
		WithError(errors),
		WithSearch(search),
	)

	d.Run()

	assert.Empty(t, errors)
	assert.Equal(t, Depth(5), search.Options.Depth)
}

func TestDebug(t *testing.T) {
	tests := []struct {
		name      string
		inputs    string
		want      bool
		wantError string
	}{
		{"debug with no arguments", "debug", false, "on/off missing"},
		{"debug with extra arguments after", "debug on extra", true, ""},
		{"debug with extra arguments in between", "debug extra on", false, ""},
		{"debug with invalid argument", "debug invalid", false, ""},
		{"debug on and off sequence", "debug on\ndebug off", false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outputs := &bytes.Buffer{}
			errors := &bytes.Buffer{}
			search := &MockSearch{}

			prelude := "uci\n"
			prolog := "\ngo\n"

			inputs := prelude + tt.inputs + prolog

			d := NewDriver(
				WithInput(strings.NewReader(inputs)),
				WithOutput(outputs),
				WithError(errors),
				WithSearch(search),
			)

			d.Run()

			if tt.wantError == "" {
				assert.Empty(t, errors)
				assert.Equal(t, tt.want, search.Options.Debug)
			} else {
				assert.Contains(t, errors.String(), tt.wantError)
			}
		})
	}
}

func TestRegress(t *testing.T) {
	tests := [...]struct {
		name  string
		input string
	}{
		{"uci move pseudo legal and illegal",
			`position fen k3r3/8/8/8/8/8/4R3/4K3 w - - 0 1 moves e2d2 e8e1
eval
`},
		{"fen file overrun",
			`position fen 3P3K/87k/8/8/8/8/8/8 b - - 0 1
eval
`},
		{"pawn on back rank",
			`position fen 4k3/8/8/8/8/8/8/R3P2K w - - 0 1
eval
`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			outputs := &bytes.Buffer{}
			errors := &bytes.Buffer{}
			search := &MockSearch{}

			d := NewDriver(
				WithInput(strings.NewReader(tt.input)),
				WithOutput(outputs),
				WithError(errors),
				WithSearch(search),
			)

			assert.NotPanics(t, d.Run)
		})
	}
}
