package storage

import (
	"context"
	"time"
)

// Bucket holds the number of available tokens left and when was the last refill for a client.
type Bucket struct {
	Tokens     int
	LastRefill time.Time
}

type Store interface {
	Update(ctx context.Context, key string, newBucket Bucket) error
	Get(ctx context.Context, key string) (Bucket, error)
}
