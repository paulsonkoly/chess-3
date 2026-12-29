//go:build tuner

package chess

type ScorePair struct {
	MG Score
	EG Score
}

func S(mg, eg Score) ScorePair { return ScorePair{MG: mg, EG: eg} }

func (a ScorePair) Add(b ScorePair) ScorePair {
	return ScorePair{MG: a.MG + b.MG, EG: a.EG + b.EG}
}

func (a ScorePair) Mul(n int) ScorePair {
	return ScorePair{MG: a.MG * Score(n), EG: a.EG * Score(n)}
}

func (a ScorePair) Lo() Score { return a.EG }
func (a ScorePair) Hi() Score { return a.MG }
