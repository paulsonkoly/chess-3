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

func NewClient(host string, port int) (Client, error) {
	addr := fmt.Sprintf("%s:%d", host, port)

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return Client{}, err
	}

	return Client{conn: conn, grpc: pb.NewDatagenClient(conn)}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) RequestOpeningKey(ctx context.Context) (int, error) {
	gKey, err := c.grpc.RequestOpeningKey(ctx, &pb.OpeningKeyRequest{})
	if err != nil {
		return 0, err
	}
	return int(gKey.GetSeed()), nil
}

func (c *Client) SendPositions(ctx context.Context, positions Positions) (Buckets, error) {
	_, err := c.grpc.SendPositions(ctx, &pb.Positions{})
	if err != nil {
		return Buckets{}, err
	}

	return Buckets{}, nil
}

