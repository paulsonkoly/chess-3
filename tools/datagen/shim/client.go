package shim

import (
	"context"
	"fmt"

	pb "github.com/paulsonkoly/chess-3/tools/datagen/grpc/datagen"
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

func (c *Client) RequestOpeningKey(ctx context.Context) (uint64, error) {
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
	resp, err := c.grpc.SendPositions(ctx, positions.Proto())
	if err != nil {
		return Buckets{}, err
	}

	counts := make([][]int32, len(resp.GetSamplers()))
	for i, s := range resp.GetSamplers() {
		counts[i] = s.GetCount()
	}
	return Buckets{counts: counts}, nil
}
