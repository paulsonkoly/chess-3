//go:build tuner

package chess

type Score float64

func LiftScore(s Score) Score { return s }

func LowerScore(s Score) Score { return s }
