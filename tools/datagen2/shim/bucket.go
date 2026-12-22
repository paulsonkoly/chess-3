package shim

import (
	pb "github.com/paulsonkoly/chess-3/tools/datagen2/grpc/datagen"
)

type Buckets struct {
	Count []int32
}

func (b Buckets) Proto() *pb.Buckets {
	return &pb.Buckets{Count: b.Count}
}
