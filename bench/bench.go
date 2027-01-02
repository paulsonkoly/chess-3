package bench

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"

	"github.com/paulsonkoly/chess-3/board"
	. "github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/search"
	"github.com/paulsonkoly/chess-3/transp"
)

func Run(set []string) {
	bout := bufio.NewWriter(os.Stdout)
	defer bout.Flush()
	allNodes := 0
	allABNodes := 0
	allTime := int64(0)
	allMoves := 0
	allFirstCuts := 0
	s := search.New(1 * transp.MegaBytes)
	for _, fen := range set {
		b := Must(board.FromFEN(fen))
		counters := search.Counters{}
		s.Go(b, search.WithDepth(16), search.WithCounters(&counters), search.WithDebug(true), search.WithOutput(bout))

		nodes := counters.Nodes
		abNodes := counters.ABNodes
		time := counters.Time
		moves := counters.Moves
		firstCuts := counters.FirstCut
		bf := math.Inf(1)
		firstCutP := "N/A"
		if abNodes > 0 {
			bf = float64(moves) / float64(abNodes)
			firstCutP = strconv.Itoa(firstCuts*100/abNodes) + "%"
		}
		fmt.Fprintf(bout, "nodes %d time %d bf %.4f first cut %s\n", nodes, time, bf, firstCutP)

		allNodes += nodes
		allABNodes += abNodes
		allTime += time
		allMoves += moves
		allFirstCuts += firstCuts
		s.Clear()
	}

	bf := math.Inf(1)
	firstCutP := "N/A"
	if allABNodes > 0 {
		bf = float64(allMoves) / float64(allABNodes)
		firstCutP = strconv.Itoa(allFirstCuts*100/allABNodes) + "%"
	}
	fmt.Fprintf(bout, "nodes %d time %d bf %.4f first cut %s\n", allNodes, allTime, bf, firstCutP)
	if allTime == 0 {
		fmt.Fprintf(bout, "nps Inf\n")
	} else {
		fmt.Fprintf(bout, "nps %d\n", 1000*allNodes/int(allTime))
	}
}
