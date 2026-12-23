package fetcher

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"subzeon/internal/ratelimit"
)

const DefaultHTTPRate = 1

type limitedTransport struct {
	base    http.RoundTripper
	limiter *ratelimit.Limiter
}

func (t limitedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.limiter.Wait(req.Context()); err != nil {
		return nil, err
	}
	return t.base.RoundTrip(req)
}

// FetchHostnames returns unique lowercase hostnames from crt.sh in first-seen order.
func FetchHostnames(domain string) ([]string, error) {
	return FetchHostnamesWithRate(domain, DefaultHTTPRate)
}

// FetchHostnamesWithRate limits HTTP request starts, including redirects.
func FetchHostnamesWithRate(domain string, perSecond int) ([]string, error) {
	if perSecond < 1 {
		return nil, fmt.Errorf("HTTP rate must be positive")
	}
	domain = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain), "."))
	if domain == "" {
		return nil, fmt.Errorf("fetch hostnames: empty domain")
	}

	endpoint := "https://crt.sh/?q=" + url.QueryEscape("%."+domain) + "&output=json"
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build crt.sh request: %w", err)
	}
	req.Header.Set("User-Agent", "subzeon/1.0")

	client := &http.Client{
		Timeout:   15 * time.Second,
		Transport: limitedTransport{base: http.DefaultTransport, limiter: ratelimit.New(perSecond)},
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query crt.sh: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("crt.sh returned %s", resp.Status)
	}

	var entries []struct {
		NameValue string `json:"name_value"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return nil, fmt.Errorf("decode crt.sh response: %w", err)
	}

	seen := make(map[string]struct{})
	hostnames := make([]string, 0, len(entries))
	for _, entry := range entries {
		for _, line := range strings.Split(entry.NameValue, "\n") {
			name := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(line), "*."))
			name = strings.TrimSuffix(name, ".")
			if name != domain && !strings.HasSuffix(name, "."+domain) {
				continue
			}
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
			hostnames = append(hostnames, name)
		}
	}
	return hostnames, nil
}
