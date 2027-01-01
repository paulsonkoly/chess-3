package shim

import (
	pb "github.com/paulsonkoly/chess-3/tools/datagen/grpc/datagen"
)

type Buckets struct {
	counts [][]int32
}

func NewBuckets(counters [][]int) *Buckets {
	counts := make([][]int32, len(counters))
	for i, c := range counters {
		row := make([]int32, len(c))
		for j, v := range c {
			row[j] = int32(v)
		}
		counts[i] = row
	}
	return &Buckets{counts: counts}
}

func (b Buckets) Len() int {
	return len(b.counts)
}

func (b Buckets) Dim(i int) int {
	return len(b.counts[i])
}

func (b Buckets) At(i, j int) int {
	return int(b.counts[i][j])
}

func (b Buckets) Proto() *pb.Buckets {
	out := &pb.Buckets{Samplers: make([]*pb.SamplerCounts, len(b.counts))}
	for i, c := range b.counts {
		out.Samplers[i] = &pb.SamplerCounts{Count: c}
	}
	return out
}
