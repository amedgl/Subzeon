package fetcher

import (
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

type scopeTransport struct{}

func (scopeTransport) RoundTrip(*http.Request) (*http.Response, error) {
	const records = `[
		{"name_value":"*.EXAMPLE.COM\napi.example.com\nother.test"},
		{"name_value":"notexample.com\nexample.com.other.test\nDev.API.Example.com."},
		{"name_value":"*.other.test\nAPI.EXAMPLE.COM.\nexample.com"}
	]`
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(records)),
	}, nil
}

func TestFetchHostnamesDomainScope(t *testing.T) {
	original := http.DefaultTransport
	http.DefaultTransport = scopeTransport{}
	t.Cleanup(func() { http.DefaultTransport = original })

	got, err := FetchHostnames(" Example.COM. ")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"example.com", "api.example.com", "dev.api.example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

type redirectTransport struct{}

func (redirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Path == "/results" {
		return scopeTransport{}.RoundTrip(req)
	}
	return &http.Response{
		StatusCode: http.StatusFound,
		Header:     http.Header{"Location": {"/results"}},
		Body:       http.NoBody,
	}, nil
}

func TestHTTPRateIncludesRedirects(t *testing.T) {
	old := http.DefaultTransport
	http.DefaultTransport = redirectTransport{}
	t.Cleanup(func() { http.DefaultTransport = old })

	start := time.Now()
	got, err := FetchHostnamesWithRate("example.com", 20)
	if err != nil || len(got) != 3 {
		t.Fatalf("got %v, error %v", got, err)
	}
	if elapsed := time.Since(start); elapsed < 50*time.Millisecond {
		t.Fatalf("redirect started too early: %v", elapsed)
	}
}
