//go:build tuner

package chess

type ScorePair [2]Score

func S(mg, eg Score) ScorePair { return ScorePair{mg, eg} }

func (a ScorePair) Add(b ScorePair) ScorePair {
	return ScorePair{a[0] + b[0], a[1] + b[1]}
}

func (a ScorePair) Mul(n int) ScorePair {
	return ScorePair{a[0] * Score(n), a[1] * Score(n)}
}

func (a ScorePair) Lo() Score { return a[1] }
func (a ScorePair) Hi() Score { return a[0] }
