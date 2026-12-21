package store

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"subzeon/internal/resolver"
)

func TestJSONLRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "records.jsonl")
	want := []resolver.Result{
		{Host: "a.test", IPs: []string{"192.0.2.1", "2001:db8::1"}, CNAME: "target.test."},
		{Host: "b.test", IPs: []string{"192.0.2.2"}},
	}
	if err := SaveJSONL(path, want); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(data, []byte("\n")) != len(want) {
		t.Fatalf("expected one line per record, got %q", data)
	}
	got, err := LoadJSONL(path)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip returned %+v, %v", got, err)
	}
	if err := SaveJSONL(path, nil); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadJSONL(path); err != nil || len(got) != 0 {
		t.Fatalf("expected empty file, got %+v, %v", got, err)
	}
}

func TestFailedSavePreservesBaseline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "baseline.jsonl")
	const original = " \r\n" + `{"host":"old.test","ips":["192.0.2.5"]}`
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	if err := SaveJSONL(path, []resolver.Result{{Host: "new.test"}, {}}); err == nil {
		t.Fatal("expected missing host error")
	}
	got, err := LoadJSONL(path)
	if err != nil || len(got) != 1 || got[0].Host != "old.test" {
		t.Fatalf("expected original baseline, got %+v, %v", got, err)
	}
}

func TestLoadJSONLReportsBadLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.jsonl")
	if err := os.WriteFile(path, []byte(`{"Host":"good.test"}`+"\n\n{"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadJSONL(path); got != nil || err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("expected error on line 3 and no partial results, got %+v, %v", got, err)
	}
}

func TestFilterNewHosts(t *testing.T) {
	baseline := []resolver.Result{{Host: " Known.TEST. ", IPs: []string{"192.0.2.1"}}}
	results := []resolver.Result{
		{Host: "first.test", IPs: []string{"192.0.2.1"}},
		{Host: "known.test", IPs: []string{"192.0.2.2"}, CNAME: "changed.test."},
		{Host: "last.test", IPs: []string{"192.0.2.3"}},
	}
	want := []resolver.Result{results[0], results[2]}
	if got := FilterNewHosts(results, baseline); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
