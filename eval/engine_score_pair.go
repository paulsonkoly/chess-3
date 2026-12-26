package eval

import (
	. "github.com/paulsonkoly/chess-3/chess"
)

type ScorePair int32

func S(a, b Score) ScorePair { return ScorePair(a)<<16 + ScorePair(b) }

func (a ScorePair) Add(b ScorePair) ScorePair {
	return a + b
}

func (a ScorePair) Mul(c int) ScorePair {
	return a * ScorePair(c)
}

func (p ScorePair) Lo() Score { return Score(p & 0xffff) }

func (p ScorePair) Hi() Score { return Score(((p + 0x8000) >> 16) & 0xffff) }
