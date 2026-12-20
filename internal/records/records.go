// Package records checks cached address records without contacting a resolver.
package records

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/netip"
	"strings"
)

type Record struct {
	Name  string  `json:"name"`
	Type  string  `json:"type"`
	Value string  `json:"value"`
	TTL   *uint32 `json:"ttl"`
}

type Status string

const (
	Valid   Status = "valid"
	Expired Status = "expired"
	Invalid Status = "invalid"
)

type Result struct {
	Line int `json:"line"`
	Record
	Age       uint32 `json:"age"`
	Remaining uint32 `json:"remaining"`
	Status    Status `json:"status"`
	Reason    string `json:"reason,omitempty"`
}

func (r Record) problem() string {
	if strings.TrimSpace(r.Name) == "" {
		return "name is required"
	}
	if r.TTL == nil {
		return "ttl is required"
	}
	ip, err := netip.ParseAddr(r.Value)
	if err != nil {
		return "invalid IP address"
	}
	switch r.Type {
	case "A":
		if !ip.Is4() {
			return "A requires IPv4"
		}
	case "AAAA":
		if !ip.Is6() || ip.Zone() != "" {
			return "AAAA requires IPv6 without a zone"
		}
	default:
		return "expected A or AAAA"
	}
	return ""
}

func check(data []byte, line int, age uint32) Result {
	r := Result{Line: line, Age: age, Status: Invalid}
	var input Record
	if data[0] != '{' || json.Unmarshal(data, &input) != nil {
		r.Reason = "invalid JSON object or field type"
		return r
	}
	r.Record = input
	r.Reason = input.problem()
	if r.Reason != "" {
		return r
	}
	if age >= *r.TTL {
		r.Status = Expired
	} else {
		r.Status = Valid
		r.Remaining = *r.TTL - age
	}
	return r
}

// Walk keeps physical line numbers even when the input contains blank lines.
// The byte offset lets file-based callers report progress without seeking.
func Walk(in io.Reader, age uint32, visit func(Result, int64) error) error {
	s := bufio.NewScanner(in)
	s.Buffer(make([]byte, 64*1024), 1024*1024)
	line := 0
	var offset int64
	for s.Scan() {
		line++
		offset += int64(len(s.Bytes())) + 1
		data := bytes.TrimSpace(s.Bytes())
		if len(data) == 0 {
			continue
		}
		if err := visit(check(data, line, age), offset); err != nil {
			return fmt.Errorf("line %d: %w", line, err)
		}
	}
	if err := s.Err(); err != nil {
		return fmt.Errorf("reading line %d: %w", line+1, err)
	}
	return nil
}
