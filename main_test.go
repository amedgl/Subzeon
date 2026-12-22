package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"subzeon/internal/resolver"
)

func TestRunFlags(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.jsonl")
	for _, tc := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"help", []string{"-h"}, 0, "default 50"},
		{"missing domain", nil, 2, "-d"},
		{"invalid concurrency", []string{"-d", "example.test", "-c", "0"}, 2, "-c"},
		{"invalid timeout", []string{"-d", "example.test", "-t", "-1"}, 2, "-t"},
		{"invalid DNS rate", []string{"-d", "example.test", "-rl", "0"}, 2, "-rl"},
		{"invalid HTTP rate", []string{"-d", "example.test", "-http-rl", "-1"}, 2, "-http-rl"},
		{"missing baseline", []string{"-d", "example.test", "-b", missing}, 1, "load baseline"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, &stdout, &stderr)
			if code != tc.code || stdout.Len() != 0 || !strings.Contains(stderr.String(), tc.want) {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestPrintSummary(t *testing.T) {
	results := []resolver.Result{
		{Host: "a.test", IPs: []string{"192.0.2.1", "2001:db8::1"}, CNAME: "target.test."},
		{Host: "longer.test", IPs: []string{"192.0.2.2"}},
	}
	var out bytes.Buffer
	if err := printSummary(&out, "example.test", 4, 3, results); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(strings.Fields(out.String()), " ")
	want := "HOST IP ADDRESSES CNAME a.test 192.0.2.1, 2001:db8::1 target.test. longer.test 192.0.2.2 - " +
		"example.test | 4 discovered | 3 resolved | 1 excluded by baseline | 2 shown"
	if got != want {
		t.Errorf("unexpected summary\n%s", out.String())
	}
}
