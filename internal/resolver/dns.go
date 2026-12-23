package resolver

import (
	"context"
	"net"
	"sync"
	"time"

	"subzeon/internal/ratelimit"
)

const DefaultRate = 10

// Result holds a host's IP addresses and its canonical name, when available.
type Result struct {
	Host  string
	IPs   []string
	CNAME string
}

// ResolveBatch returns hosts with at least one IP address, in input order.
// Both lookups share a per-host timeout. A nonpositive timeout returns no results.
// A nonpositive worker count uses one worker.
func ResolveBatch(hosts []string, workers int, timeoutMs int) []Result {
	return ResolveBatchWithRate(hosts, workers, timeoutMs, DefaultRate)
}

// ResolveBatchWithRate shares a single hostname start rate across all workers.
func ResolveBatchWithRate(hosts []string, workers, timeoutMs, perSecond int) []Result {
	if len(hosts) == 0 || timeoutMs <= 0 || perSecond < 1 {
		return nil
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(hosts) {
		workers = len(hosts)
	}

	// Prefer Go's resolver so CNAME lookups respect the deadline on Windows.
	resolver := &net.Resolver{PreferGo: true, Dial: net.DefaultResolver.Dial}
	timeout := time.Duration(timeoutMs) * time.Millisecond
	limiter := ratelimit.New(perSecond)
	jobs := make(chan int)
	results := make([]Result, len(hosts))
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for i := range jobs {
				// Start the DNS timeout only after admission.
				limiter.Wait(context.Background())
				results[i] = resolveHost(resolver, hosts[i], timeout)
			}
		}()
	}
	for i := range hosts {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	resolved := results[:0]
	for _, result := range results {
		if len(result.IPs) > 0 {
			resolved = append(resolved, result)
		}
	}
	return resolved
}

func resolveHost(resolver *net.Resolver, host string, timeout time.Duration) Result {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ips, err := resolver.LookupHost(ctx, host)
	if err != nil || len(ips) == 0 {
		return Result{}
	}
	cname, _ := resolver.LookupCNAME(ctx, host)
	return Result{Host: host, IPs: ips, CNAME: cname}
}
