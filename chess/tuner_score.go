//go:build tuner

package chess

import "fmt"

type Score int16

func LiftScore(s Score) Score { return s }

func LowerScore(s Score) Score { return s }
