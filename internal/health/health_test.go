package health

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHandler(t *testing.T) {
	tests := []struct {
		name       string
		ping       func(context.Context) error
		statusCode int
		body       string
	}{
		{
			name:       "healthy",
			ping:       func(context.Context) error { return nil },
			statusCode: http.StatusOK,
		},
		{
			name:       "unhealthy",
			ping:       func(context.Context) error { return errors.New("database unavailable") },
			statusCode: http.StatusServiceUnavailable,
			body:       "mongo unreachable\n",
		},
		{
			name: "bounded probe",
			ping: func(ctx context.Context) error {
				deadline, ok := ctx.Deadline()
				if !ok || time.Until(deadline) > Timeout {
					t.Error("probe context has no bounded deadline")
				}
				return errors.New("database unavailable")
			},
			statusCode: http.StatusServiceUnavailable,
			body:       "mongo unreachable\n",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
			Handler(test.ping).ServeHTTP(recorder, request)
			if recorder.Code != test.statusCode {
				t.Fatalf("status = %d, want %d", recorder.Code, test.statusCode)
			}
			if got := recorder.Body.String(); got != test.body {
				t.Fatalf("body = %q, want %q", got, test.body)
			}
		})
	}
}

func TestCheck(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	_, port, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if err := Check(port); err != nil {
		t.Fatalf("Check() error = %v", err)
	}
}
