package hashsvc

import (
	"context"
	"errors"

	"github.com/kulichkoff/pastor/gen/hashsvc/v1"
)

type HashServer struct {
	hashsvc.UnimplementedHashServiceServer
	pool *SlugPool
}

func NewHashServer(pool *SlugPool) *HashServer {
	return &HashServer{
		pool: pool,
	}
}

func (s *HashServer) AcquireHash(ctx context.Context, req *hashsvc.AcquireHashRequest) (*hashsvc.AcquireHashResponse, error) {
	// Grab a slug instantly from the pre-generated pool channel
	slug := s.pool.Pull()
	if slug == "" {
		return nil, errors.New("hash pool exhausted or context cancelled")
	}

	// Return the structured protobuf response
	return &hashsvc.AcquireHashResponse{
		Hash: slug,
	}, nil
}
