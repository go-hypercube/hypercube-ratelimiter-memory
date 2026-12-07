// Package memory implements process-local rate limiting without background workers.
package memory

import (
	"context"
	"sync"
	"time"

	rl "github.com/go-hypercube/go-hypercube/ratelimiter"
	"github.com/go-hypercube/go-hypercube/ratelimiter/engine"
)

// Limiter owns independently namespaced in-process state.
type Limiter struct {
	mu     sync.Mutex
	policy rl.Policy
	states map[string]*engine.State
	now    func() time.Time
}

// New creates a limiter. Each instance owns a distinct budget.
func New(p rl.Policy) (*Limiter, error) { return NewWithClock(p, time.Now) }

// NewWithClock supplies a concurrency-safe clock, primarily for deterministic tests.
func NewWithClock(p rl.Policy, now func() time.Time) (*Limiter, error) {
	p, err := p.Normalize()
	if err != nil {
		return nil, err
	}
	if now == nil {
		return nil, rl.ErrInvalidPolicy
	}
	return &Limiter{policy: p, states: make(map[string]*engine.State), now: now}, nil
}

// Allow atomically admits the full cost or rejects it without consuming quota.
func (l *Limiter) Allow(ctx context.Context, key string, cost int64) (rl.Result, error) {
	if cost <= 0 {
		return rl.Result{}, rl.ErrInvalidCost
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return rl.Result{}, err
	}
	s := l.states[key]
	if s == nil {
		s = &engine.State{}
		l.states[key] = s
	}
	return engine.Advance(l.policy, s, l.now().UnixMicro(), cost), nil
}

// DeleteExpired removes safely discardable state and returns the number removed.
func (l *Limiter) DeleteExpired(ctx context.Context) (int64, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	now := l.now().UnixMicro()
	var n int64
	for k, s := range l.states {
		if s.Expires <= now {
			delete(l.states, k)
			n++
		}
	}
	return n, nil
}

var _ rl.Limiter = (*Limiter)(nil)
