package memory

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	rl "github.com/go-hypercube/go-hypercube/ratelimiter"
	"github.com/go-hypercube/go-hypercube/ratelimiter/ratelimitertest"
)

func TestConcurrency(t *testing.T) {
	for _, a := range []rl.Algorithm{rl.FixedWindow, rl.SlidingWindow, rl.SlidingWindowCounter, rl.TokenBucket, rl.GCRA} {
		t.Run(string(a), func(t *testing.T) {
			now := time.Unix(100, 0)
			l, e := NewWithClock(rl.Policy{Algorithm: a, Limit: 20, Period: time.Second}, func() time.Time { return now })
			if e != nil {
				t.Fatal(e)
			}
			var wg sync.WaitGroup
			var accepted atomic.Int64
			for i := 0; i < 100; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					r, e := l.Allow(context.Background(), "a", 1)
					if e != nil {
						t.Error(e)
					}
					if r.Allowed {
						accepted.Add(1)
					}
				}()
			}
			wg.Wait()
			if accepted.Load() != 20 {
				t.Fatal(accepted.Load())
			}
			if n, e := l.DeleteExpired(context.Background()); e != nil || n != 0 {
				t.Fatal(n, e)
			}
			now = now.Add(3 * time.Second)
			if n, e := l.DeleteExpired(context.Background()); e != nil || n != 1 {
				t.Fatal(n, e)
			}
			r, e := l.Allow(context.Background(), "a", 20)
			if e != nil || !r.Allowed {
				t.Fatal(r, e)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, e = l.Allow(ctx, "b", 1); !errors.Is(e, context.Canceled) {
				t.Fatal(e)
			}
			if _, e = l.Allow(context.Background(), "b", 0); !errors.Is(e, rl.ErrInvalidCost) {
				t.Fatal(e)
			}
		})
	}
}

func TestContract(t *testing.T) {
	ratelimitertest.Run(t, func(t *testing.T, p rl.Policy) (rl.Limiter, rl.Limiter) {
		t.Helper()
		l, e := New(p)
		if e != nil {
			t.Fatal(e)
		}
		return l, l
	})
}
