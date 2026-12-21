package fetcher

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// FetchHostnames returns unique lowercase hostnames from crt.sh in first-seen order.
func FetchHostnames(domain string) ([]string, error) {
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

	client := &http.Client{Timeout: 15 * time.Second}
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
