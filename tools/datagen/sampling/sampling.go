package sampling

import "slices"

type Discretiser interface {
	Dim() int      // Dim is the number of buckets
	Value(any) int // Value maps a data sample to a bucket index
}

// Combined is a cross combination of many discretisers.
type Combined struct {
	ds []Discretiser
}

func NewCombined(ds ...Discretiser) Combined {
	return Combined{ds: ds}
}

func (c Combined) Dim() int {
	p := 1
	for _, d := range c.ds {
		p *= d.Dim()
	}
	return p
}

func (c Combined) Value(datum any) int {
	ix := 0
	stride := 1

	for _, d := range slices.Backward(c.ds) {
		ix += d.Value(datum) * stride
		stride *= d.Dim()
	}

	return ix
}
