package shim

import (
	"context"
	"fmt"

	pb "github.com/paulsonkoly/chess-3/tools/datagen2/grpc/datagen"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn *grpc.ClientConn
	grpc pb.DatagenClient
}

func NewClient(host string, port int) (*Client, error) {
	addr := fmt.Sprintf("%s:%d", host, port)

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &Client{conn: conn, grpc: pb.NewDatagenClient(conn)}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) RequestOpeningKey(ctx context.Context) (int64, error) {
	gKey, err := c.grpc.RequestOpeningKey(ctx, &pb.OpeningKeyRequest{})
	if err != nil {
		return 0, err
	}
	return gKey.GetSeed(), nil
}

func (c *Client) GetConfig(ctx context.Context) (GameConfig, error) {
	resp, err := c.grpc.GetConfig(ctx, &pb.ConfigRequest{})
	if err != nil {
		return GameConfig{}, err
	}

	return GameConfigFromProto(resp), nil
}

func (c *Client) SendPositions(ctx context.Context, positions Positions) (Buckets, error) {
	pbPositions := &pb.Positions{Positions: make([]*pb.Position, 0, len(positions.Positions))}
	for _, p := range positions.Positions {
		pbPositions.Positions = append(pbPositions.Positions, &pb.Position{
			Fen:      p.FEN,
			Wdl:      int32(p.WDL),
			BestMove: int32(p.BM),
			Score:    int32(p.Score),
			Bucket:   int32(p.BinIx),
		})
	}

	resp, err := c.grpc.SendPositions(ctx, pbPositions)
	if err != nil {
		return Buckets{}, err
	}

	return Buckets{Count: resp.GetCount()}, nil
}
