package fetcher

import (
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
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
