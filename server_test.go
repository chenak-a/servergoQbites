package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestHealthcheck(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		want       int
	}{
		{name: "healthy", statusCode: http.StatusOK, want: 0},
		{name: "unhealthy", statusCode: http.StatusServiceUnavailable, want: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/healthz" {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.WriteHeader(test.statusCode)
			}))
			defer server.Close()

			u, err := url.Parse(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			if got := healthcheck(u.Port()); got != test.want {
				t.Fatalf("healthcheck() = %d, want %d", got, test.want)
			}
		})
	}
}
