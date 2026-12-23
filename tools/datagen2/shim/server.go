package shim

import (
	"context"
	"errors"
	"net"

	pb "github.com/paulsonkoly/chess-3/tools/datagen2/grpc/datagen"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ServerConfig struct {
	GameConfig  GameConfig
	OpeningSeed uint64

	Positions chan<- *Positions
	Buckets   <-chan *Buckets
}

type Server struct {
	grpc    *grpc.Server
	datagen datagenServer
}

func NewServer(cfg ServerConfig) *Server {
	grpcServer := grpc.NewServer()
	s := datagenServer{
		gameConfig:  cfg.GameConfig,
		openingSeed: cfg.OpeningSeed,
		positions:   cfg.Positions,
		buckets:     cfg.Buckets,
	}
	pb.RegisterDatagenServer(grpcServer, s)
	return &Server{datagen: s, grpc: grpcServer}
}

func (s *Server) Serve(lis net.Listener) error {
	if err := s.grpc.Serve(lis); err != nil {
		if errors.Is(err, grpc.ErrServerStopped) {
			return nil
		}
		return err
	}
	return nil
}

func (s *Server) GracefulStop() {
	s.grpc.GracefulStop()
}

func (s *Server) Stop() {
	s.grpc.Stop()
}

type datagenServer struct {
	pb.UnimplementedDatagenServer
	gameConfig  GameConfig
	openingSeed uint64
	positions   chan<- *Positions
	buckets     <-chan *Buckets
}

func (s datagenServer) GetConfig(context.Context, *pb.ConfigRequest) (*pb.Config, error) {
	return s.gameConfig.Proto(), nil
}

func (s datagenServer) RequestOpeningKey(context.Context, *pb.OpeningKeyRequest) (*pb.OpeningKey, error) {
	return &pb.OpeningKey{Seed: s.openingSeed}, nil
}

func (s datagenServer) SendPositions(ctx context.Context, req *pb.Positions) (*pb.Buckets, error) {
	positions := PositionsFromProto(req)

	select {
	case s.positions <- positions:
	case <-ctx.Done():
		return nil, status.Error(codes.Canceled, "client gone")
	}

	select {
	case buckets := <-s.buckets:
		return buckets.Proto(), nil
	case <-ctx.Done():
		return nil, status.Error(codes.Canceled, "client gone")
	}
}
