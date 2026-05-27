package limiter

import (
	"context"
	"testing"
	"time"

	"github.com/HyperNaser/rate-limiter/internal/storage"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
	"github.com/google/uuid"
)

type MockStorage struct {
}

func (m *MockStorage) Get(ctx context.Context, key string) (storage.Bucket, error) {
	return storage.Bucket{}, nil
}

func (m *MockStorage) Update(ctx context.Context, key string, newBucket storage.Bucket) error {
	return nil
}

func TestIsAllowed(t *testing.T) {
	apiKey := uuid.New().String()
	rules := Rules{
		RefillInterval: time.Second,
		RefillAmount:   10,
		BucketCapacity: 100,
	}
	result, err := IsAllowed(context.Background(), &MockStorage{}, apiKey, &rules)
	require.NoError(t, err)

	assert.True(t, result.Allowed)
	assert.Equal(t, 99, result.Remaining)
	assert.InDelta(t, time.Second, result.ResetIn, float64(10*time.Millisecond))
}
