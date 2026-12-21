//go:build !tuner

package chess

import "fmt"

type Score int16

func LiftScore(s Score) int { return int(s) }

func LowerScore(s int) Score { return Score(s) }

const (
	Inf = Score(10_000)  // Inf is the checkmate score.
	Inv = Score(-11_000) // Inv is an invalid score. It is guaranteed to be less than any valid scores.
)

func (s Score) IsMate() bool {
	return s <= -Inf+MaxPlies || s >= Inf-MaxPlies
}

func (s Score) String() string {
	if s == Inv {
		return "Inv"
	}

	a := Abs(s)
	if a >= Inf-MaxPlies {
		diff := Inf - a
		sign := ""

		if s < 0 {
			sign = "-"
		}

		return fmt.Sprintf("mate %s%d", sign, (diff+1)/2)
	}

	return fmt.Sprintf("cp %d", s)
}
