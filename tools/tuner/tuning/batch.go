package tuning

import "iter"

// Range is an index range. Start is inclusive End is non-inclusive.
type Range struct {
	Start int
	End   int
}

// Number of elements in r.
func (r Range) Len() int { return r.End - r.Start }

func Batches(numEntries int) iter.Seq[Range] {
	return func(yield func(Range) bool) {
		for start := 0; start < numEntries; start += NumLinesInBatch {
			end := min(start+NumLinesInBatch, numEntries)
			if !yield(Range{Start: start, End: min(numEntries, end)}) {
				return
			}
		}
	}
}

// Chunks iterates chunks in a batch. Normally count number of chunks are
// iterated, on small batches we keep chunk size consistent with full batches,
// rather than keeping the number of chunks, so you might get fewer chunks on
// the last truncated batch.
//
// Note: count must be positive.
func Chunks(count int, batch Range) iter.Seq[Range] {
	return func(yield func(Range) bool) {
		numLinesInChunk := (NumLinesInBatch + count - 1) / count
		for start := batch.Start; start < batch.End; start += numLinesInChunk {
			end := min(start+numLinesInChunk, batch.End)
			if !yield(Range{Start: start, End: end}) {
				return
			}
		}
	}
}
