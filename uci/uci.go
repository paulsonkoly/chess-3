package uci

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/debug"
	"github.com/paulsonkoly/chess-3/eval"
	"github.com/paulsonkoly/chess-3/move"
	"github.com/paulsonkoly/chess-3/params"
	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/transp"

	. "github.com/paulsonkoly/chess-3/chess"
)

const (
	defaultHash    = 1
	minimalHash    = 1
	maximalHash    = 1024
	OutputBufDepth = 4 // Depth of the output channel.
)

var GitVersion = "dev"

// Driver is an UCI (universal chess interface) driver for the underlying chess
// engine logic. It is responsible to receive and interpret UCI protocol
// commands and invoke relevant engine functions - such as search in turn. It
// is also responsible for handling asynchronous searches and issuing stop to
// the engine code if needed.
type Driver struct {
	board      *board.Board
	search     Search
	input      *bufio.Scanner
	output     *output
	err        io.Writer
	inputLines chan string
	debug      bool
	ponder     bool
}

// output is an io.Writer that synchronizes writes through a write channel
// passed in on creation. It serves as the output sink for all uci/search
// goroutine.
type output struct {
	writer  io.Writer
	channel chan *[]byte
	pool    sync.Pool
}

func newOutput(w io.Writer, c chan *[]byte) *output {
	return &output{writer: w, channel: c}
}

// Write implements io.Writer for uci output sink. It is not meant for public
// consumption.
// Note: this function assumes that it is called from Driver.Run(), which
// inject the channel.
func (o *output) Write(buf []byte) (int, error) {
	cpy, ok := o.pool.Get().(*[]byte)
	if ok && cap(*cpy) >= len(buf) {
		// if we don't have enough capacity not returning the cpy to pool results
		// in better pool reuse.
		*cpy = (*cpy)[:len(buf)]
		copy(*cpy, buf)
	} else {
		alloc := slices.Clone(buf)
		cpy = &alloc
	}
	o.channel <- cpy
	return len(buf), nil
}

type Search interface {
	Go(*board.Board, ...search.Option) (Score, move.Move, move.Move)
	Clear()
	ResizeTT(int)
}

type driverOpts struct {
	input  io.Reader
	output io.Writer
	err    io.Writer
	search Search
}

// WithInput replaces the default os.Stdin in the driver with the user specified io.Reader.
func WithInput(input io.Reader) DriverOpt { return func(o *driverOpts) { o.input = input } }

// WithOutput replaces the default os.Stdout in the driver with the user specified io.Writer.
func WithOutput(output io.Writer) DriverOpt { return func(o *driverOpts) { o.output = output } }

// WithError replaces the default os.Stderr in the driver with the user specified io.Writer.
func WithError(err io.Writer) DriverOpt { return func(o *driverOpts) { o.err = err } }

// WithSearch replaces the default Search with the user specified one.
func WithSearch(s Search) DriverOpt { return func(o *driverOpts) { o.search = s } }

// DriverOpt is an option for creating a new UCI driver.
type DriverOpt func(*driverOpts)

// NewDriver creates a new UCI driver based on opts.
func NewDriver(opts ...DriverOpt) *Driver {
	actual := driverOpts{
		input:  os.Stdin,
		output: os.Stdout,
		err:    os.Stderr,
	}

	for _, opt := range opts {
		opt(&actual)
	}

	if actual.search == nil {
		actual.search = search.New(1 * transp.MegaBytes)
	}

	return &Driver{
		board:  board.StartPos(),
		search: actual.search,
		input:  bufio.NewScanner(actual.input),
		output: newOutput(actual.output, nil),
		err:    actual.err,
	}
}

// Run executes an input loop reading from stdin and in parallel running and
// controlling the search. It supports search interrupts with time control or
// stop command.
func (d *Driver) Run() {
	d.inputLines = make(chan string)
	d.output.channel = make(chan *[]byte, OutputBufDepth)

	wg := sync.WaitGroup{}
	wg.Go(func() {
		d.readInput()
		close(d.inputLines)
	})

	wg.Go(func() {
		d.handleInput()
		close(d.output.channel)
	})

	wg.Go(func() {
		d.writeOutput()
	})

	wg.Wait()
}

func (d *Driver) readInput() {
	for d.input.Scan() {
		line := d.input.Text()
		d.inputLines <- line

		if firstWord(line) == "quit" {
			return
		}
	}
}

func (d *Driver) writeOutput() {
	for line := range d.output.channel {
		for cnt := 0; cnt < len(*line); {
			curr, err := d.output.writer.Write((*line)[cnt:])
			if err != nil {
				fmt.Fprintln(d.err, err)
				break
			}
			cnt += curr
		}
		d.output.pool.Put(line)
	}
}

func (d *Driver) handleInput() {
	for line := range d.inputLines {
		d.handleCommand(line)
	}
}

func (d *Driver) handleCommand(command string) {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return
	}

	switch parts[0] {
	case "uci":
		fmt.Fprintf(d.output, "id name chess-3 %s\n", GitVersion)
		fmt.Fprintln(d.output, "id author Paul Sonkoly")
		fmt.Fprintf(d.output, "option name Hash type spin default %d min %d max %d\n", defaultHash, minimalHash, maximalHash)
		// these are here to conform ob. we don't actually support these options.
		fmt.Fprintln(d.output, "option name Threads type spin default 1 min 1 max 1")
		fmt.Fprintln(d.output, "option name Ponder type check default false")
		// spsa options
		fmt.Fprint(d.output, params.UCIOptions())
		fmt.Fprintln(d.output, "uciok")

	case "ucinewgame":
		d.search.Clear()

	case "position":
		d.handlePosition(parts[1:])

	case "go":
		if d.handleGo(parts[1:]) {
			return
		}

	case "fen":
		fmt.Fprintln(d.output, d.board.FEN())

	case "setoption":
		d.handleSetOption(parts[1:])

	case "eval":
		d.handleEval()

	case "perft":
		d.handlePerft(parts[1:])

	case "debug":
		if len(parts) < 2 {
			fmt.Fprintln(d.err, "on/off missing")
			break
		}

		switch parts[1] {
		case "on":
			d.debug = true

		case "off":
			d.debug = false
		}

	case "quit":
		return

	case "isready":
		fmt.Fprintln(d.output, "readyok")

	case "spsa":
		fmt.Fprint(d.output, params.OpenbenchInfo())
	}
}

func (d *Driver) handlePerft(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(d.err, "depth missing")
		return
	}

	depth, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Fprintln(d.err, err)
		return
	}
	if depth < 0 || depth > 30 {
		fmt.Fprintln(d.err, "unsupported depth")
		return
	}

	start := time.Now()
	result := debug.Perft(d.board, Depth(depth), true)
	elapsed := time.Since(start)

	nps := float64(result) / elapsed.Seconds()
	fmt.Fprintf(d.output, "%.4f nps\n%d\n", nps, result)
}

func (d *Driver) handleSetOption(args []string) {
	if len(args) < 4 {
		fmt.Fprintln(d.err, "argument missing")
		return
	}
	if args[0] != "name" || args[2] != "value" {
		return
	}

	arg1 := strings.ToLower(args[1])
	arg3 := strings.ToLower(args[3])

	switch arg1 {

	case "hash":
		val, err := strconv.Atoi(arg3)
		if err != nil || val < minimalHash || val > maximalHash {
			return
		}

		d.search.ResizeTT(val * transp.MegaBytes)

	case "ponder":
		switch arg3 {
		case "true":
			d.ponder = true
		case "false":
			d.ponder = false

		default:
			fmt.Fprintf(d.err, "wrong argument %s", arg3)
		}

	default:
		val, err := strconv.Atoi(arg3)
		if err != nil {
			return
		}
		if err := params.Set(arg1, val); err != nil {
			fmt.Fprintln(d.err, err)
		}
	}
}

func (d *Driver) handlePosition(args []string) {
	if len(args) == 0 {
		return
	}

	switch args[0] {

	case "startpos":
		d.board = board.StartPos()
		if len(args) > 2 && args[1] == "moves" {
			d.applyMoves(args[2:])
		}

	case "fen":
		if len(args) < 7 {
			fmt.Fprintf(d.err, "not enough arguments %d\n", len(args))
			return
		}

		fen := strings.Join(args[1:7], " ")
		b, err := board.FromFEN(fen)
		if err != nil {
			fmt.Fprintf(d.err, "invalid fen %v\n", err)
			return
		}
		if err := b.Valid(); err != nil {
			fmt.Fprintln(d.err, err)
			return
		}
		d.board = b

		if len(args) >= 8 && args[7] == "moves" {
			d.applyMoves(args[8:])
		}
	}
}

func (d *Driver) applyMoves(moves []string) {
	b := d.board
	for _, ms := range moves {
		m, err := parseUCIMove(b, ms)

		if err != nil {
			fmt.Fprintln(d.err, err)
			return
		}

		rev := b.MakeMove(m)
		if b.InCheck(b.STM.Flip()) {
			b.UndoMove(m, rev)
			fmt.Fprintf(d.err, "%s leaves the king in check\n", ms)
			return
		}
	}
}

func parseUCIMove(b *board.Board, uciM string) (move.Move, error) {
	if len(uciM) != 4 && len(uciM) != 5 {
		return 0, errors.New("invalid uci move")
	}
	from := Square((uciM[0] - 'a') + (uciM[1]-'1')*8)
	to := Square((uciM[2] - 'a') + (uciM[3]-'1')*8)
	if from < A1 || from > H8 || to < A1 || to > H8 {
		return 0, errors.New("invalid uci move")
	}
	var promo Piece
	if len(uciM) == 5 {
		switch uciM[4] {
		case 'q':
			promo = Queen
		case 'r':
			promo = Rook
		case 'b':
			promo = Bishop
		case 'n':
			promo = Knight
		default:
			return 0, errors.New("invalid uci move")
		}
	}

	m := move.From(from) | move.To(to) | move.Promo(promo)
	if !b.IsPseudoLegal(m) {
		return 0, errors.New("uci move not pseudo-legal")
	}

	return m, nil
}

func (d *Driver) handleEval() {
	fmt.Fprintln(d.output, eval.New().Score(d.board, &eval.Coefficients))
}

type timeControl struct {
	wtime     int64 // White time in milliseconds
	btime     int64 // Black time in milliseconds
	winc      int64 // White increment per move in milliseconds
	binc      int64 // Black increment per move in milliseconds
	mtime     int64 // move time
	movestogo int   // uci movestogo option
}

func (tc timeControl) timedMode(stm Color) bool {
	return (stm == White && tc.wtime > 0) || (stm == Black && tc.btime > 0) || tc.mtime > 0
}

const (
	TimeSafetyMargin = 30
	PredictedMoves   = 30
	TimeInf          = int64(1 << 50)
)

func (tc timeControl) softLimit(stm Color) int64 {
	if tc.mtime > 0 {
		return tc.mtime
	}

	movestogo := PredictedMoves
	if 0 < tc.movestogo && tc.movestogo < PredictedMoves {
		movestogo = tc.movestogo
	}

	if stm == White && tc.wtime > 0 {
		return tc.wtime/int64(movestogo) + tc.winc/2
	}

	if stm == Black && tc.btime > 0 {
		return tc.btime/int64(movestogo) + tc.binc/2
	}

	return TimeInf
}

func (tc timeControl) hardLimit(stm Color) int64 {
	if tc.mtime > 0 {
		return tc.mtime
	}

	timeLeft := TimeInf

	if stm == White && tc.wtime > 0 {
		timeLeft = tc.wtime
	}

	if stm == Black && tc.btime > 0 {
		timeLeft = tc.btime
	}

	if timeLeft <= TimeSafetyMargin {
		// we are losing on time anyway, but at least allocate time
		return timeLeft
	}

	return Clamp(4*tc.softLimit(stm), TimeSafetyMargin, timeLeft-TimeSafetyMargin)
}

var goArgsWithVal = [...]string{"wtime", "btime", "winc", "binc", "depth", "nodes", "movetime", "movestogo"}

func (d *Driver) handleGo(args []string) (quit bool) {
	opts := make([]search.Option, 0, 4)

	ponder := false

	tc := timeControl{}

	for i := range args {
		if slices.Contains(goArgsWithVal[:], args[i]) && len(args) <= i+1 {
			fmt.Fprintln(d.err, "argument missing")
			return false
		}

		switch args[i] {
		case "ponder":
			ponder = d.ponder
		case "wtime":
			tc.wtime = parseInt64(args[i+1])
		case "btime":
			tc.btime = parseInt64(args[i+1])
		case "winc":
			tc.winc = parseInt64(args[i+1])
		case "binc":
			tc.binc = parseInt64(args[i+1])
		case "depth":
			depth := Depth(parseInt(args[i+1]))
			opts = append(opts, search.WithDepth(depth))
		case "nodes":
			nodes := parseInt(args[i+1])
			opts = append(opts, search.WithNodes(nodes))
		case "movetime":
			tc.mtime = parseInt64(args[i+1])
		case "movestogo":
			tc.movestogo = parseInt(args[i+1])
		}
	}

	stm := d.board.STM
	if tc.timedMode(stm) {
		opts = append(opts, search.WithSoftTime(tc.softLimit(stm)))
	}

	var ponderHit chan time.Time
	if ponder {
		ponderHit = make(chan time.Time, 1)
		opts = append(opts, search.WithPonderHit(ponderHit))
		defer close(ponderHit)
	}

	if d.debug {
		opts = append(opts, search.WithDebug(true))
	}

	opts = append(opts, search.WithOutput(d.output))

	// stop is always needed in order to support stop command, regardless of timeouts.
	stop := make(chan struct{})
	searchFin := make(chan struct{})

	opts = append(opts, search.WithStop(stop))

	wg := sync.WaitGroup{}

	// search interrupt goroutine
	wg.Go(func() {
		defer close(stop)

		var hardTimer *time.Timer
		var hardC <-chan time.Time
		if !ponder && tc.timedMode(stm) {
			hardTimer = time.NewTimer(time.Duration(tc.hardLimit(stm)) * time.Millisecond)
			hardC = hardTimer.C
			defer hardTimer.Stop()
		}

		for {
			// there are a set of reasons why the search needs interrupting.
			//  - stop command
			//  - quit command
			//  - hard timeout reached

			select {

			case <-searchFin:
				return

			case <-hardC:
				return

			case line, ok := <-d.inputLines:

				if !ok {
					return // d.readInput is finished.
				}

				cmd := firstWord(line)

				switch cmd {

				case "ponderhit":
					if ponderHit != nil {
						ponderHit <- time.Now()
						ponderHit = nil
					}
					if ponder && tc.timedMode(stm) {
						hardTimer = time.NewTimer(time.Duration(tc.hardLimit(stm)) * time.Millisecond)
						hardC = hardTimer.C
						defer hardTimer.Stop()
					}

				case "stop":
					return

				case "quit":
					quit = true
					return

				case "isready":
					fmt.Fprintln(d.output, "readyok")
				}
			}
		}
	})

	_, bm, pm := d.search.Go(d.board, opts...)
	close(searchFin)

	wg.Wait()

	// printing "bestmove" signals the end of the search to the GUI, thus it is
	// delayed until the interrupt goroutine finished. This sets clear semantics
	// on the UCI requirement to accept stop while the search is running.
	// Although UCI is not clear on what "search is running" means. For us it is
	// defined as the duration starting with receiving a go command and ending
	// with responding with "bestmove".
	if pm != 0 && d.ponder {
		fmt.Fprintf(d.output, "bestmove %s ponder %s\n", bm, pm)
	} else {
		fmt.Fprintf(d.output, "bestmove %s\n", bm)
	}

	return quit
}

func parseInt(value string) int {
	result, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return result
}

func parseInt64(value string) int64 {
	result, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0
	}
	return result
}

func firstWord(s string) string {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}

	start := i
	for i < len(s) && s[i] != ' ' && s[i] != '\t' {
		i++
	}

	return s[start:i]
}
