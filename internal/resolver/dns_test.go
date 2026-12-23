package resolver

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

func TestRateSharedAcrossWorkers(t *testing.T) {
	// Literal IPs resolve locally. Disable network access for CNAME queries.
	old := net.DefaultResolver
	net.DefaultResolver = &net.Resolver{Dial: func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("offline")
	}}
	t.Cleanup(func() { net.DefaultResolver = old })

	hosts := []string{"192.0.2.1", "192.0.2.2", "192.0.2.3"}
	start := time.Now()
	got := ResolveBatchWithRate(hosts, 3, 1000, 20)
	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Fatalf("three hosts at 20/s finished too early: %v", elapsed)
	}
	if len(got) != len(hosts) {
		t.Fatalf("unexpected results: %+v", got)
	}
	for i, host := range hosts {
		if got[i].Host != host {
			t.Fatalf("result %d: got %q, want %q", i, got[i].Host, host)
		}
	}
}
