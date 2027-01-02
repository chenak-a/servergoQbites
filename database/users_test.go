package database

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chenak/hackernews/graph"
	"github.com/chenak/hackernews/graph/generated"
	"github.com/chenak/hackernews/internal/httpapi"
	"github.com/chenak/hackernews/market"
	"github.com/chenak/hackernews/users"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestMissingUserErrorAcrossCapabilities(t *testing.T) {
	for _, tt := range []struct {
		name string
		call func(*Store, string) error
	}{
		{"market domain", func(s *Store, name string) error {
			_, err := s.MarketDomain().User(context.Background(), name)
			return err
		}},
		{"market adapter", func(s *Store, name string) error {
			_, err := s.MarketData().User(context.Background(), name)
			return err
		}},
		{"database store", func(s *Store, name string) error { _, err := s.User(context.Background(), name); return err }},
		{"user domain", func(s *Store, name string) error {
			_, err := s.UserDomain().User(context.Background(), name)
			return err
		}},
		{"user adapter", func(s *Store, name string) error { _, err := s.UserData().User(context.Background(), name); return err }},
	} {
		for _, user := range []struct{ name, want string }{
			{"ana", `user "ana": not found`},
			{`a"b`, `user "a\"b": not found`},
		} {
			runMocked(t, tt.name+"/"+user.name, []bson.D{found()}, func(mt *mtest.T, s *Store) {
				err := tt.call(s, user.name)
				if err == nil || err.Error() != user.want || !errors.Is(err, ErrNotFound) ||
					!errors.Is(err, market.ErrNotFound) || !errors.Is(err, users.ErrNotFound) {
					mt.Fatalf("error = %v, want %q and all not-found identities", err, user.want)
				}
			})
		}
	}
}

func TestMissingUserGraphQLErrorAcrossResolvers(t *testing.T) {
	for _, modern := range []bool{false, true} {
		name := "legacy"
		if modern {
			name = "user capability"
		}
		runMocked(t, name, []bson.D{found()}, func(mt *mtest.T, s *Store) {
			var root generated.ResolverRoot = &graph.Resolver{Market: s.MarketData()}
			if modern {
				root = graph.WithUsers(root, s.UserData())
			}
			req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(`{"query":"{ User(nameuser:\"ana\") { nameuser } }"}`))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			httpapi.New(root, nil, nil, false).ServeHTTP(rec, req)
			var result struct {
				Errors []struct {
					Message string `json:"message"`
				} `json:"errors"`
				Data any `json:"data"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
				mt.Fatal(err)
			}
			if rec.Code != http.StatusOK || len(result.Errors) != 1 ||
				result.Errors[0].Message != `user "ana": not found` || result.Data != nil {
				mt.Fatalf("status = %d, response = %s", rec.Code, rec.Body.String())
			}
		})
	}
}
