package shim

import (
	"context"
	"math/rand/v2"
	"net"

	"github.com/paulsonkoly/chess-3/board"
	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/move"
	pb "github.com/paulsonkoly/chess-3/tools/datagen2/grpc/datagen"
	"google.golang.org/grpc"
)

type Server struct {
	grpc    *grpc.Server
	datagen datagenServer
}

func NewServer(openingKey int64) *Server {
	var opts []grpc.ServerOption
	grpcServer := grpc.NewServer(opts...)
	s := datagenServer{
		seed: openingKey,
	}
	pb.RegisterDatagenServer(grpcServer, s)
	return &Server{datagen: s, grpc: grpcServer}
}

func (s *Server) Serve(lis net.Listener) error {
	return s.grpc.Serve(lis)
}

func (s *Server) Stop() {
	s.grpc.Stop()
}

type datagenServer struct {
	seed int64
	pb.UnimplementedDatagenServer
}

func (d datagenServer) RequestOpeningKey(_ context.Context, _ *pb.OpeningKeyRequest) (*pb.OpeningKey, error) {
	seed := rand.Int64N(d.seed)
	return &pb.OpeningKey{
		Seed: int64(seed),
	}, nil
}

func (d datagenServer) SendPositions(ctx context.Context, positions *pb.Positions) (*pb.Buckets, error) {
	return nil, nil
}
