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
	buckets map[string]storage.Bucket
}

func (m *MockStorage) Get(ctx context.Context, key string) (storage.Bucket, error) {
	if bucket, ok := m.buckets[key]; ok {
		return bucket, nil
	}

	return storage.Bucket{}, nil
}

func (m *MockStorage) Update(ctx context.Context, key string, newBucket storage.Bucket) error {
	m.buckets[key] = newBucket
	return nil
}

func (m *MockStorage) SimulateTimePassing(time time.Duration) {
	for key, bucket := range m.buckets {
		bucket.LastRefill = bucket.LastRefill.Add(-time) // this is a hack lol, but it works sooooo
		m.buckets[key] = bucket
	}
}

func TestIsAllowed(t *testing.T) {
	t.Run("new apiKey's first request", func(t *testing.T) {
		apiKey := uuid.New().String()
		rules := Rules{
			RefillInterval: time.Second,
			RefillAmount:   10,
			BucketCapacity: 100,
		}
		storage := MockStorage{
			map[string]storage.Bucket{},
		}
		result, err := IsAllowed(context.Background(), &storage, apiKey, &rules)
		require.NoError(t, err)

		assert.True(t, result.Allowed)
		assert.Equal(t, 99, result.Remaining)
		assert.InDelta(t, time.Second, result.ResetIn, float64(10*time.Millisecond))
	})

	t.Run("new apiKey's second request", func(t *testing.T) {
		apiKey := uuid.New().String()
		rules := Rules{
			RefillInterval: time.Second,
			RefillAmount:   10,
			BucketCapacity: 100,
		}
		storage := MockStorage{
			map[string]storage.Bucket{},
		}
		_, err := IsAllowed(context.Background(), &storage, apiKey, &rules)
		require.NoError(t, err)
		result, err := IsAllowed(context.Background(), &storage, apiKey, &rules)
		require.NoError(t, err)

		assert.True(t, result.Allowed)
		assert.Equal(t, 98, result.Remaining)
		assert.InDelta(t, time.Second, result.ResetIn, float64(10*time.Millisecond))
	})

	t.Run("rules limit hit", func(t *testing.T) {
		apiKey := uuid.New().String()
		rules := Rules{
			RefillInterval: time.Second,
			RefillAmount:   0,
			BucketCapacity: 1,
		}
		storage := MockStorage{
			map[string]storage.Bucket{},
		}
		_, err := IsAllowed(context.Background(), &storage, apiKey, &rules)
		require.NoError(t, err)
		result, err := IsAllowed(context.Background(), &storage, apiKey, &rules)
		require.NoError(t, err)

		assert.False(t, result.Allowed)
		assert.Equal(t, 0, result.Remaining)
		assert.InDelta(t, time.Second, result.ResetIn, float64(10*time.Millisecond))
	})

	t.Run("2 different apiKeys", func(t *testing.T) {
		apiKey1 := uuid.New().String()
		apiKey2 := uuid.New().String()
		rules := Rules{
			RefillInterval: time.Second,
			RefillAmount:   0,
			BucketCapacity: 1,
		}
		storage := MockStorage{
			map[string]storage.Bucket{},
		}
		result1, err := IsAllowed(context.Background(), &storage, apiKey1, &rules)
		require.NoError(t, err)

		assert.True(t, result1.Allowed)
		assert.Equal(t, 0, result1.Remaining)
		assert.InDelta(t, time.Second, result1.ResetIn, float64(10*time.Millisecond))

		_, err = IsAllowed(context.Background(), &storage, apiKey2, &rules)
		require.NoError(t, err)
		result2, err := IsAllowed(context.Background(), &storage, apiKey2, &rules)
		require.NoError(t, err)

		assert.False(t, result2.Allowed)
		assert.Equal(t, 0, result2.Remaining)
		assert.InDelta(t, time.Second, result2.ResetIn, float64(10*time.Millisecond))
	})

	t.Run("tokens refill", func(t *testing.T) {
		apiKey := uuid.New().String()
		rules := Rules{
			RefillInterval: time.Second,
			RefillAmount:   1,
			BucketCapacity: 1,
		}
		storage := MockStorage{
			map[string]storage.Bucket{},
		}
		_, err := IsAllowed(context.Background(), &storage, apiKey, &rules)
		require.NoError(t, err)
		storage.SimulateTimePassing(time.Second)
		result, err := IsAllowed(context.Background(), &storage, apiKey, &rules)
		require.NoError(t, err)

		assert.True(t, result.Allowed)
		assert.Equal(t, 0, result.Remaining)
		assert.InDelta(t, time.Second, result.ResetIn, float64(10*time.Millisecond))
	})
}
