//go:build !tuner

package chess

type ScorePair int32

func S(p, b Score) ScorePair { return ScorePair(p)<<16 + ScorePair(b) }

func (p ScorePair) Add(b ScorePair) ScorePair {
	return p + b
}

func (p ScorePair) Mul(c int) ScorePair {
	return p * ScorePair(c)
}

func (p ScorePair) Lo() Score { return Score(p & 0xffff) }

func (p ScorePair) Hi() Score { return Score(((p + 0x8000) >> 16) & 0xffff) }
