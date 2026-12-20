package records

import (
	"errors"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	for _, tc := range []struct {
		data      string
		want      Status
		remaining uint32
	}{
		{`{"name":"lab.test","type":"A","value":"192.0.2.1","ttl":300}`, Valid, 210},
		{`{"name":"lab.test","type":"AAAA","value":"2001:db8::1","ttl":91}`, Valid, 1},
		{`{"name":"lab.test","type":"AAAA","value":"2001:db8::1","ttl":90}`, Expired, 0},
		{`{"name":"lab.test","type":"A","value":"192.0.2.1","ttl":0}`, Expired, 0},
		{`{"name":"lab.test","type":"A","value":"2001:db8::1","ttl":60}`, Invalid, 0},
		{`{"name":"lab.test","type":"AAAA","value":"192.0.2.1","ttl":90}`, Invalid, 0},
		{`{"name":"lab.test","type":"AAAA","value":"fe80::1%eth0","ttl":100}`, Invalid, 0},
		{`{"name":"lab.test","type":"A","value":"192.0.2.1"}`, Invalid, 0},
		{`{"name":"lab.test","type":"A","value":"192.0.2.1","ttl":-1}`, Invalid, 0},
		{`{"name":"lab.test","type":"A","value":"bad","ttl":60}`, Invalid, 0},
		{`{"name":"lab.test","type":"TXT","value":"192.0.2.1","ttl":60}`, Invalid, 0},
		{`{"name":" ","type":"A","value":"192.0.2.1","ttl":60}`, Invalid, 0},
		{"null", Invalid, 0},
	} {
		got := check([]byte(tc.data), 1, 90)
		if got.Status != tc.want || got.Remaining != tc.remaining || (got.Reason != "") != (got.Status == Invalid) {
			t.Errorf("%s: %+v", tc.data, got)
		}
	}
}

func TestWalkErrors(t *testing.T) {
	stop := errors.New("stop")
	f := func(Result, int64) error { return stop }
	if err := Walk(strings.NewReader("{}\n"), 0, f); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	if err := Walk(strings.NewReader(strings.Repeat("x", 1<<20)), 0, f); err == nil || errors.Is(err, stop) {
		t.Fatal("expected size error")
	}
}
