package database

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestPaperAccountsQueriesAndErrors(t *testing.T) {
	runMocked(t, "bounded reads", []bson.D{found(bson.D{{Key: "_id", Value: "bot"}}), found(), found()}, func(mt *mtest.T, s *Store) {
		bot, err := s.PaperAccounts().PaperBot(context.Background())
		if err != nil || bot == nil || bot.Slots == nil || bot.Trades == nil || bot.Curve == nil {
			mt.Fatalf("bot = %+v, error = %v; want non-nil lists", bot, err)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 3 {
			mt.Fatalf("got %d commands, want 3", len(events))
		}
		for i, field := range []string{"t", "_id"} {
			cmd := events[i+1].Command
			if cmd.Lookup("sort", field).AsInt64() != -1 || cmd.Lookup("limit").AsInt64() != MaxPaperRows {
				mt.Errorf("unexpected bounded query: %v", cmd)
			}
		}
	})
	failure := mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Name: "Unauthorized", Message: "denied"})
	for _, tt := range []struct {
		name    string
		replies []bson.D
	}{
		{"account", []bson.D{failure}},
		{"trades", []bson.D{found(bson.D{{Key: "_id", Value: "bot"}}), failure}},
		{"curve", []bson.D{found(bson.D{{Key: "_id", Value: "bot"}}), found(), failure}},
	} {
		runMocked(t, tt.name, tt.replies, func(mt *mtest.T, s *Store) {
			if bot, err := s.PaperAccounts().PaperBot(context.Background()); err == nil || bot != nil {
				mt.Errorf("bot = %+v, error = %v; want a read error", bot, err)
			}
		})
	}
}
