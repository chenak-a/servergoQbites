// Package health owns the process health probe and its HTTP endpoint.
package health

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"
)

const Timeout = 3 * time.Second

// Handler reports whether the supplied dependency probe succeeds.
func Handler(ping func(context.Context) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), Timeout)
		defer cancel()
		if err := ping(ctx); err != nil {
			http.Error(w, "mongo unreachable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}

// Check probes the local server's health endpoint.
func Check(port string) error {
	u := url.URL{
		Scheme: "http",
		Host:   net.JoinHostPort("127.0.0.1", port),
		Path:   "/healthz",
	}
	client := &http.Client{Timeout: Timeout}
	resp, err := client.Get(u.String())
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz: %s", resp.Status)
	}
	return nil
}
