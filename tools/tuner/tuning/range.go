package tuning

import "iter"

// Range is an index range. Start is inclusive End is non-inclusive.
type Range struct {
	Start int
	End   int
}

// RangeUpTo n gives 0..n.
func RangeUpTo(n int) Range { return Range{End: n} }

// Number of elements in r.
func (r Range) Len() int { return r.End - r.Start }

// Slices iterates slices of size size of r. The last slice might be smaller.
func (r Range) Slices(size int) iter.Seq[Range] {
	return func(yield func(Range) bool) {
		for x := r.Start; x < r.End; x += size {
			y := min(x+size, r.End)
			if !yield(Range{Start: x, End: y}) {
				return
			}
		}
	}
}
