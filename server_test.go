package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/99designs/gqlgen/graphql/introspection"
	"github.com/chenak/hackernews/graph/generated"
	"github.com/chenak/hackernews/graph/model"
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

func TestHTTPHandlerRoutes(t *testing.T) {
	for _, tt := range []struct {
		name       string
		pingErr    error
		wantStatus int
		wantBody   string
	}{
		{name: "healthy", wantStatus: http.StatusOK},
		{name: "unhealthy", pingErr: errors.New("unavailable"), wantStatus: http.StatusServiceUnavailable, wantBody: "mongo unreachable\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			h := newHTTPHandler(&candleResolver{}, func(ctx context.Context) error {
				calls++
				if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > healthTimeout {
					t.Errorf("health check deadline = %v, present = %v", deadline, ok)
				}
				return tt.pingErr
			}, map[string]bool{"https://example.com": true}, false)

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
			if rec.Code != tt.wantStatus || rec.Body.String() != tt.wantBody || calls != 1 {
				t.Fatalf("healthz: status %d, body %q, ping calls %d", rec.Code, rec.Body.String(), calls)
			}

			req := httptest.NewRequest(http.MethodOptions, "/query", nil)
			req.Header.Set("Origin", "https://example.com")
			rec = httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "https://example.com" {
				t.Fatalf("query preflight: status %d, headers %v", rec.Code, rec.Header())
			}
			if rec := postQuery(t, h, "{ holdings { symbol } }", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "AMD") {
				t.Fatalf("query: status %d, body %s", rec.Code, rec.Body)
			}
			rec = httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
			if rec.Code != http.StatusNotFound {
				t.Fatalf("disabled playground: status %d", rec.Code)
			}
		})
	}

	h := newHTTPHandler(&candleResolver{}, func(context.Context) error { return nil }, nil, true)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/query") {
		t.Fatalf("enabled playground: status %d, body %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("healthz with playground: status %d, body %s", rec.Code, rec.Body)
	}
	if rec := postQuery(t, h, "{ holdings { symbol } }", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "AMD") {
		t.Fatalf("query with playground: status %d, body %s", rec.Code, rec.Body)
	}
}

// candleResolver answers candles queries and removeHolding, and counts them.
type candleResolver struct {
	generated.QueryResolver
	generated.MutationResolver
	calls atomic.Int32
}

func (r *candleResolver) Query() generated.QueryResolver { return r }

func (r *candleResolver) Mutation() generated.MutationResolver { return r }

func (r *candleResolver) RemoveHolding(context.Context, string) ([]*model.Holding, error) {
	r.calls.Add(1)
	return []*model.Holding{}, nil
}

func (r *candleResolver) Holdings(context.Context) ([]*model.Holding, error) {
	bought := &model.HoldingTradeInput{Day: 1000, Units: 2, Money: 50.5, Currency: "CAD"}
	return []*model.Holding{{Symbol: "AMD"}, {Symbol: "NVDA", Trades: []*model.HoldingTradeInput{bought}}}, nil
}

func (r *candleResolver) Candles(context.Context, string, *float64, int) (*model.CandlePage, error) {
	r.calls.Add(1)
	return &model.CandlePage{Data: []*model.Data{}}, nil
}

func postQuery(t *testing.T, h http.Handler, query string, vars map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	return post(t, h, map[string]any{"query": query, "variables": vars})
}

func post(t *testing.T, h http.Handler, params map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestQueryHandlerEnforcesTheComplexityLimit(t *testing.T) {
	resolver := &candleResolver{}
	h := newQueryHandler(resolver, nil)
	const one = `query($n: Int!) { a: candles(name: "X", limit: $n) { hasMore } }`
	const two = `query($n: Int!) { a: candles(name: "X", limit: $n) { hasMore } b: candles(name: "X", limit: $n) { hasMore } }`

	if rec := postQuery(t, h, one, map[string]any{"n": 5000}); strings.Contains(rec.Body.String(), "errors") || resolver.calls.Load() != 1 {
		t.Fatalf("one 5000-bar query: %d calls, %s", resolver.calls.Load(), rec.Body)
	}
	resolver.calls.Store(0)
	rec := postQuery(t, h, two, map[string]any{"n": 5000})
	if !strings.Contains(rec.Body.String(), "COMPLEXITY_LIMIT_EXCEEDED") || resolver.calls.Load() != 0 {
		t.Fatalf("fan-out: %d calls, %s", resolver.calls.Load(), rec.Body)
	}
	// A limit that does not fit an int cannot be priced, so it must not run.
	if rec := postQuery(t, h, one, map[string]any{"n": json.Number("99999999999999999999")}); !strings.Contains(rec.Body.String(), "errors") || resolver.calls.Load() != 0 {
		t.Fatalf("out-of-range limit: %d calls, %s", resolver.calls.Load(), rec.Body)
	}
}

// Expanding these fragments under __schema would take validation hours, so this
// also proves that the guard runs first, including for a persisted query sent
// again as only its hash.
func TestQueryHandlerGuardsBeforeValidation(t *testing.T) {
	h := newQueryHandler(&candleResolver{}, nil)
	var query strings.Builder
	query.WriteString("{ __schema { ...F0 } } fragment F40 on __Schema { description }")
	for i := range 40 {
		fmt.Fprintf(&query, " fragment F%d on __Schema { ...F%d ...F%d }", i, i+1, i+1)
	}
	persisted := map[string]any{"persistedQuery": map[string]any{
		"version": 1, "sha256Hash": fmt.Sprintf("%x", sha256.Sum256([]byte(query.String()))),
	}}
	for _, params := range []map[string]any{
		{"query": query.String(), "extensions": persisted},
		{"extensions": persisted},
	} {
		done := make(chan string, 1)
		go func() { done <- post(t, h, params).Body.String() }()
		select {
		case body := <-done:
			if !strings.Contains(body, "COMPLEXITY_LIMIT_EXCEEDED") {
				t.Errorf("query sent = %t: %s", params["query"] != nil, body)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("still running after 5s")
		}
	}
}

// Any website can make the owner's browser send these, without a CORS preflight.
func TestMutationsRunOnlyFromAJSONPost(t *testing.T) {
	const mutation = `mutation { removeHolding(symbol: "X") { symbol } }`
	body, err := json.Marshal(map[string]any{"query": mutation})
	if err != nil {
		t.Fatal(err)
	}
	resolver := &candleResolver{}
	h := newQueryHandler(resolver, nil)

	form := "--b\r\nContent-Disposition: form-data; name=\"operations\"\r\n\r\n" + string(body) +
		"\r\n--b\r\nContent-Disposition: form-data; name=\"map\"\r\n\r\n{}\r\n--b--\r\n"
	for _, tt := range []struct{ name, method, target, contentType, body string }{
		{"multipart form", http.MethodPost, "/query", "multipart/form-data; boundary=b", form},
		{"url-encoded form", http.MethodPost, "/query", "application/x-www-form-urlencoded", "query=" + url.QueryEscape(mutation)},
		{"JSON sent as text", http.MethodPost, "/query", "text/plain", string(body)},
		{"no content type", http.MethodPost, "/query", "", string(body)},
		{"link", http.MethodGet, "/query?query=" + url.QueryEscape(mutation), "", ""},
	} {
		req := httptest.NewRequest(tt.method, tt.target, strings.NewReader(tt.body))
		if tt.contentType != "" {
			req.Header.Set("Content-Type", tt.contentType)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if resolver.calls.Load() != 0 {
			t.Fatalf("%s: the mutation ran, %s", tt.name, rec.Body)
		}
	}
	if rec := postQuery(t, h, mutation, nil); resolver.calls.Load() != 1 {
		t.Fatalf("JSON: %d calls, %s", resolver.calls.Load(), rec.Body)
	}
}

func TestQueryHandlerAnswersIntrospection(t *testing.T) {
	rec := postQuery(t, newQueryHandler(&candleResolver{}, nil), introspection.Query, nil)
	if body := rec.Body.String(); strings.Contains(body, `"errors"`) || !strings.Contains(body, `"CandlePage"`) {
		t.Fatalf("status %d, body %.300s", rec.Code, body)
	}
}

// A null list of one holding would take all of them out of the answer.
func TestHoldingsWithoutTradesHaveAnEmptyList(t *testing.T) {
	rec := postQuery(t, newQueryHandler(&candleResolver{}, nil), `{ holdings { symbol trades { day units money currency given } } }`, nil)
	const want = `{"data":{"holdings":[{"symbol":"AMD","trades":[]},` +
		`{"symbol":"NVDA","trades":[{"day":1000,"units":2,"money":50.5,"currency":"CAD","given":false}]}]}}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestQueryHandlerRejectsLargeBodies(t *testing.T) {
	resolver := &candleResolver{}
	h := newQueryHandler(resolver, nil)
	query := `{ candles(name: "X", limit: 1) { hasMore } } #` + strings.Repeat("x", maxRequestBytes)
	rec := postQuery(t, h, query, nil)
	if rec.Code != http.StatusRequestEntityTooLarge || !json.Valid(rec.Body.Bytes()) || resolver.calls.Load() != 0 {
		t.Fatalf("status %d, %d calls, body %s", rec.Code, resolver.calls.Load(), rec.Body)
	}
}

func TestCORS(t *testing.T) {
	const listed = "https://app.example"
	h := corsMiddleware(parseOrigins(listed), http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "served")
	}))
	for _, tt := range []struct {
		name, method, origin string
		wantAllow            string
		wantStatus           int
		wantBody             string
	}{
		{"listed origin", http.MethodPost, listed, listed, http.StatusOK, "served"},
		{"unlisted origin", http.MethodPost, "https://evil.example", "", http.StatusOK, "served"},
		{"no origin", http.MethodPost, "", "", http.StatusOK, "served"},
		{"preflight", http.MethodOptions, listed, listed, http.StatusNoContent, ""},
		{"unlisted preflight", http.MethodOptions, "https://evil.example", "", http.StatusNoContent, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/query", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tt.wantAllow {
				t.Errorf("allowed origin = %q, want %q", got, tt.wantAllow)
			}
			if rec.Code != tt.wantStatus || rec.Body.String() != tt.wantBody {
				t.Errorf("got %d %q, want %d %q", rec.Code, rec.Body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}

func TestParseOrigins(t *testing.T) {
	for csv, want := range map[string]map[string]bool{
		"":                              {},
		" , ,":                          {},
		"https://a.test":                {"https://a.test": true},
		" https://a.test ,https://b.x,": {"https://a.test": true, "https://b.x": true},
	} {
		if got := parseOrigins(csv); !maps.Equal(got, want) {
			t.Errorf("parseOrigins(%q) = %v, want %v", csv, got, want)
		}
	}
}
