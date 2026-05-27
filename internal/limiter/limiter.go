package limiter

import (
	"context"
	"time"

	"github.com/HyperNaser/rate-limiter/internal/storage"
)

// Result holds the rate limiting state for a specific client request
type Result struct {
	ResetIn   time.Duration // How long until their limit fully resets?
	Remaining int           // How many requests does the client have left?
	Allowed   bool          // Should the request be let through?
}

type Rules struct {
	RefillInterval time.Duration
	RefillAmount   int
	BucketCapacity int
}

func IsAllowed(ctx context.Context, store storage.Store, key string, rules *Rules) (Result, error) {
	bucket, err := store.Get(ctx, key)
	if err != nil {
		return Result{}, err
	}

	if bucket.LastRefill.IsZero() {
		bucket.Tokens = rules.BucketCapacity
		bucket.LastRefill = time.Now()
	}

	if elapsed := time.Since(bucket.LastRefill); elapsed >= rules.RefillInterval {
		refills := int(elapsed / rules.RefillInterval)

		refillAmount := refills * rules.RefillAmount

		bucket.Tokens += refillAmount
		if bucket.Tokens > rules.BucketCapacity {
			bucket.Tokens = rules.BucketCapacity
		}

		// Instead of simply going with time.Now(); because we don't want to lose already made progress towards next refill
		bucket.LastRefill = bucket.LastRefill.Add(time.Duration(refills) * rules.RefillInterval)
	}

	// Consume a token for the request if allowed
	allowed := bucket.Tokens > 0
	if allowed {
		bucket.Tokens--
	}

	err = store.Update(ctx, key, bucket)
	if err != nil {
		return Result{}, err
	}

	elapsedSinceLast := time.Since(bucket.LastRefill)
	resetIn := max(rules.RefillInterval-elapsedSinceLast, 0)

	return Result{
		ResetIn:   resetIn,
		Remaining: bucket.Tokens,
		Allowed:   allowed,
	}, nil
}
