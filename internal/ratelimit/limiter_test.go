package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestIndependentLimits(t *testing.T) {
	a, b := New(1), New(1)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	for _, l := range []*Limiter{a, b} {
		if err := l.Wait(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Wait(ctx); err != context.DeadlineExceeded {
		t.Fatalf("expected cancellation while waiting, got %v", err)
	}
}

func TestCanceledWaitPreservesPermit(t *testing.T) {
	l := New(1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := l.Wait(ctx); err != context.Canceled {
		t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer stop()
	if err := l.Wait(ctx); err != nil {
		t.Fatal(err)
	}
}
