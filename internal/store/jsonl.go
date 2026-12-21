package store

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"subzeon/internal/resolver"
)

// SaveJSONL replaces path with one JSON object per result. The previous file
// stays in place until all records have been written and the file is closed.
func SaveJSONL(path string, results []resolver.Result) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".jsonl-*")
	if err != nil {
		return err
	}

	err = writeJSONL(file, results)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(file.Name(), path)
	}
	if err != nil {
		os.Remove(file.Name())
		return fmt.Errorf("save %q: %w", path, err)
	}
	return nil
}

func writeJSONL(w io.Writer, results []resolver.Result) error {
	buf := bufio.NewWriter(w)
	enc := json.NewEncoder(buf)
	for i, result := range results {
		if hostKey(result.Host) == "" {
			return fmt.Errorf("record %d: missing host", i+1)
		}
		if err := enc.Encode(result); err != nil {
			return fmt.Errorf("record %d: %w", i+1, err)
		}
	}
	return buf.Flush()
}

// LoadJSONL reads a baseline in file order, skipping blank lines.
func LoadJSONL(path string) ([]resolver.Result, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var results []resolver.Result
	reader := bufio.NewReader(file)
	for line := 1; ; line++ {
		data, err := reader.ReadBytes('\n')
		if err != nil && err != io.EOF {
			return nil, fmt.Errorf("read %q line %d: %w", path, line, err)
		}
		if len(bytes.TrimSpace(data)) > 0 {
			var result resolver.Result
			if err := json.Unmarshal(data, &result); err != nil {
				return nil, fmt.Errorf("decode %q line %d: %w", path, line, err)
			}
			if hostKey(result.Host) == "" {
				return nil, fmt.Errorf("decode %q line %d: missing host", path, line)
			}
			results = append(results, result)
		}
		if err == io.EOF {
			return results, nil
		}
	}
}

// FilterNewHosts keeps results absent from the baseline in their original order.
// Matching ignores case, surrounding whitespace, and a final DNS dot.
func FilterNewHosts(results, baseline []resolver.Result) []resolver.Result {
	known := make(map[string]struct{}, len(baseline))
	for _, record := range baseline {
		known[hostKey(record.Host)] = struct{}{}
	}
	var filtered []resolver.Result
	for _, result := range results {
		if _, found := known[hostKey(result.Host)]; !found {
			filtered = append(filtered, result)
		}
	}
	return filtered
}

func hostKey(host string) string {
	return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
}
