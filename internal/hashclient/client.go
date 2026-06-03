package hashclient

import (
	"context"
	"fmt"

	"github.com/kulichkoff/pastor/gen/hashsvc/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type Client struct {
	conn *grpc.ClientConn
	stub hashsvc.HashServiceClient
}

// NewClient creates a gRPC connection and the client stub.
// The caller must call Close() when done.
func NewClient(addr string) (*Client, error) {
	// Dial with a timeout and block until the connection is ready.
	// On production, it is preferable to use TLS; here we use insecure for containers network.
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect hash service at %s: %w", addr, err)
	}

	stub := hashsvc.NewHashServiceClient(conn)
	return &Client{conn: conn, stub: stub}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

// AcquireHash wraps the gRPC call with proper error handling.
func (c *Client) AcquireHash(ctx context.Context) (hash string, err error) {
	resp, err := c.stub.AcquireHash(ctx, &hashsvc.AcquireHashRequest{})
	if err != nil {
		st, _ := status.FromError(err)
		return "", fmt.Errorf("hash generation failed (code=%s): %w", st.Code(), err)
	}
	return resp.Hash, nil
}
