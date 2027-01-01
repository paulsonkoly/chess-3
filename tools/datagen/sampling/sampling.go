package sampling

type Discretiser interface {
	Dim() int
	Value(BWDL) int
}

func NewCounters(ds []Discretiser) [][]int {
	counters := make([][]int, len(ds))
	for i, d := range ds {
		counters[i] = make([]int, d.Dim())
	}
	return counters
}
