// Package ratelimit spaces operation starts without accumulating burst capacity.
package ratelimit

import (
	"context"
	"time"
)

// Limiter serializes access to the next available start time.
type Limiter struct {
	interval time.Duration
	next     chan time.Time
}

// New creates a limiter with an immediate first permit.
func New(perSecond int) *Limiter {
	if perSecond < 1 {
		panic("ratelimit: rate must be positive")
	}
	// Round up to avoid exceeding rates that do not divide a second evenly.
	l := &Limiter{
		interval: (time.Second-1)/time.Duration(perSecond) + 1,
		next:     make(chan time.Time, 1),
	}
	l.next <- time.Time{}
	return l
}

// Wait admits one operation or returns the context error without using a permit.
func (l *Limiter) Wait(ctx context.Context) error {
	var next time.Time
	select {
	case <-ctx.Done():
		return ctx.Err()
	case next = <-l.next:
	}
	defer func() { l.next <- next }()
	if delay := time.Until(next); delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	next = time.Now().Add(l.interval)
	return nil
}
