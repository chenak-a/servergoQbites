// Package httpapi assembles the HTTP API independently of server lifecycle.
package httpapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/chenak/hackernews/graph"
	"github.com/chenak/hackernews/graph/generated"
	"github.com/vektah/gqlparser/v2/ast"
)

const (
	// The UI's largest query is about 1.5 KB and a broker's list of trades up to
	// 100 KB for every 1,000 of them.
	maxRequestBytes = 1 << 20
	// HealthTimeout bounds both the health endpoint and the local healthcheck.
	HealthTimeout = 3 * time.Second
)

// corsMiddleware echoes the request origin only when it is in `allowed`. The
// web UI is served same-origin through the Vite proxy and needs no CORS.
func corsMiddleware(allowed map[string]bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept")
			w.Header().Set("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ParseOrigins reads the allowed browser origins from a comma-separated list.
func ParseOrigins(csv string) map[string]bool {
	out := map[string]bool{}
	for _, o := range strings.Split(csv, ",") {
		if o = strings.TrimSpace(o); o != "" {
			out[o] = true
		}
	}
	return out
}

// limitBody rejects bodies over maxRequestBytes with 413. It reads the body up
// front because gqlgen reports a failed read with status 200.
func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBytes))
		if err != nil {
			status, msg := http.StatusBadRequest, "could not read request body"
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				status = http.StatusRequestEntityTooLarge
				msg = fmt.Sprintf("request body exceeds %d bytes", tooLarge.Limit)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			fmt.Fprintf(w, `{"errors":[{"message":%q}],"data":null}`, msg)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}

// newQueryHandler serves /query with the query-size, complexity, body-size and
// CORS rules applied.
//
// It takes JSON only. A form or a WebSocket needs no CORS preflight, so with
// those any website open in the owner's browser could run mutations here.
func newQueryHandler(resolvers generated.ResolverRoot, origins map[string]bool) http.Handler {
	srv := handler.New(generated.NewExecutableSchema(graph.NewConfig(resolvers)))
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})
	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))
	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{Cache: lru.New[string](100)})
	srv.Use(graph.QueryGuard{})
	srv.Use(extension.FixedComplexityLimit(graph.MaxComplexity))
	return corsMiddleware(origins, limitBody(srv))
}

// New assembles the HTTP routes using the supplied resolvers and health check.
func New(resolvers generated.ResolverRoot, ping func(context.Context) error, origins map[string]bool, enablePlayground bool) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/query", newQueryHandler(resolvers, origins))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), HealthTimeout)
		defer cancel()
		if err := ping(ctx); err != nil {
			http.Error(w, "mongo unreachable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	if enablePlayground {
		mux.Handle("/", playground.Handler("GraphQL playground", "/query"))
	}
	return mux
}
