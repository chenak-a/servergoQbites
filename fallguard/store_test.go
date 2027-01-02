package fallguard

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

type symbolsStub struct {
	err            error
	crypto, stocks []string
	name           string
}

func (s *symbolsStub) ValidateSymbol(_ context.Context, name string) error {
	s.name = name
	return s.err
}
func (s *symbolsStub) ListSymbols(context.Context) ([]string, []string, error) {
	return s.crypto, s.stocks, s.err
}

func TestDomainSymbolFailureStopsReads(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("failure", func(mt *mtest.T) {
		failure := errors.New("registry unavailable")
		symbols := &symbolsStub{err: failure}
		store := NewStore(mt.Client.Database("market"), mt.Client.Database("desk"), symbols)
		if got, err := store.FallGuard(context.Background(), "NVDA"); got != nil || !errors.Is(err, failure) || symbols.name != "NVDA" {
			mt.Fatalf("panel = %v, error = %v, symbol = %q", got, err, symbols.name)
		}
		if got, err := store.GuardStances(context.Background()); got != nil || !errors.Is(err, failure) {
			mt.Fatalf("stances = %v, error = %v", got, err)
		}
		if events := mt.GetAllStartedEvents(); len(events) != 0 {
			mt.Fatalf("unexpected database reads: %v", events)
		}
	})
}

func TestRuleStoreHasNoRateMethod(t *testing.T) {
	type rateReader interface {
		DollarRates(context.Context, *float64) (*DollarRates, error)
	}
	if _, ok := any(NewRuleStore(nil, nil, nil)).(rateReader); ok {
		t.Fatal("rule store unexpectedly provides currency rates")
	}
	if _, ok := any(NewStore(nil, nil, nil)).(rateReader); !ok {
		t.Fatal("legacy store no longer provides currency rates")
	}
}

func TestRuleStoreUsesSuppliedSymbolsAndOwnerDatabase(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("stances and curve", func(mt *mtest.T) {
		mt.AddMockResponses(
			mtest.CreateCursorResponse(0, "market.guard_panels", mtest.FirstBatch, bson.D{{Key: "_id", Value: "NVDA"}, {Key: "part", Value: 0.5}}),
			mtest.CreateCursorResponse(0, "desk.paperbot_account", mtest.FirstBatch, bson.D{{Key: "n", Value: 0}}),
			mtest.CreateCursorResponse(0, "desk.paperbot_curve_guard", mtest.FirstBatch, bson.D{{Key: "_id", Value: 10.0}, {Key: "equity", Value: 20.0}}),
		)
		store := NewRuleStore(mt.Client.Database("market"), mt.Client.Database("desk"), &symbolsStub{stocks: []string{"NVDA"}})
		stances, err := store.GuardStances(context.Background())
		if err != nil || len(stances) != 1 || stances[0].Symbol != "NVDA" || stances[0].Part != 0.5 {
			mt.Fatalf("stances = %+v, error = %v", stances, err)
		}
		since := 5.0
		points, err := store.GuardCurve(context.Background(), &since)
		if err != nil || len(points) != 1 || points[0].T != 10 || points[0].Equity != 20 {
			mt.Fatalf("points = %+v, error = %v", points, err)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 3 || events[0].Command.Lookup("$db").StringValue() != "market" ||
			events[1].Command.Lookup("$db").StringValue() != "desk" ||
			events[2].Command.Lookup("$db").StringValue() != "desk" ||
			events[2].Command.Lookup("find").StringValue() != "paperbot_curve_guard" ||
			events[2].Command.Lookup("filter", "_id", "$gte").Double() != since {
			mt.Fatalf("unexpected commands: %v", events)
		}
	})
}

func TestDomainReadsUseCorrectDatabases(t *testing.T) {
	ctx := context.Background()
	cursor := func(docs ...bson.D) bson.D {
		return mtest.CreateCursorResponse(0, "test.collection", mtest.FirstBatch, docs...)
	}
	for _, tt := range []struct {
		name           string
		replies        []bson.D
		call           func(*Store) error
		db, collection string
	}{
		{"panel", []bson.D{cursor()}, func(s *Store) error { _, err := s.FallGuard(ctx, "NVDA"); return err }, "market", "guard_panels"},
		{"stances", []bson.D{cursor()}, func(s *Store) error { _, err := s.GuardStances(ctx); return err }, "market", "guard_panels"},
		{"rates", []bson.D{cursor()}, func(s *Store) error { _, err := s.DollarRates(ctx, nil); return err }, "market", "rule_inputs"},
		{"past", []bson.D{cursor()}, func(s *Store) error { _, err := s.GuardPast(ctx); return err }, "desk", "paperbot_past"},
		{"account", []bson.D{cursor(bson.D{{Key: "n", Value: 0}}), cursor()}, func(s *Store) error { _, err := s.GuardAccount(ctx); return err }, "desk", "paperbot_account"},
		{"curve", []bson.D{cursor(bson.D{{Key: "n", Value: 0}}), cursor()}, func(s *Store) error { _, err := s.GuardCurve(ctx, nil); return err }, "desk", "paperbot_curve_guard"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
			mt.Run("read", func(mt *mtest.T) {
				mt.AddMockResponses(tt.replies...)
				store := NewStore(mt.Client.Database("market"), mt.Client.Database("desk"), &symbolsStub{stocks: []string{"NVDA"}})
				if err := tt.call(store); err != nil {
					mt.Fatal(err)
				}
				events := mt.GetAllStartedEvents()
				for _, e := range events {
					if got := e.Command.Lookup("$db").StringValue(); got != tt.db {
						mt.Fatalf("database = %s, want %s", got, tt.db)
					}
				}
				last := events[len(events)-1]
				if got := last.Command.Lookup(last.CommandName).StringValue(); got != tt.collection {
					mt.Fatalf("collection = %s, want %s", got, tt.collection)
				}
			})
		})
	}
}

func TestDomainPropagatesMongoFailure(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("curve account lookup", func(mt *mtest.T) {
		mt.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 123, Message: "unavailable"}))
		store := NewStore(mt.DB, mt.DB, &symbolsStub{})
		if got, err := store.GuardCurve(context.Background(), nil); got != nil || err == nil {
			mt.Fatalf("curve = %v, error = %v", got, err)
		}

		if events := mt.GetAllStartedEvents(); len(events) != 1 {
			mt.Fatalf("database calls = %d, want 1", len(events))
		}
	})
}

func TestDomainStancesUsesSuppliedRegistry(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("registered symbols", func(mt *mtest.T) {
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "market.guard_panels", mtest.FirstBatch,
			bson.D{{Key: "_id", Value: "NVDA"}, {Key: "part", Value: 0.5}, {Key: "since", Value: 7.0}}))
		store := NewStore(mt.Client.Database("market"), mt.Client.Database("desk"),
			&symbolsStub{crypto: []string{"BTCUSDT"}, stocks: []string{"NVDA"}})
		got, err := store.GuardStances(context.Background())
		if err != nil || len(got) != 1 || got[0].Symbol != "NVDA" || got[0].Part != 0.5 || got[0].Since == nil || *got[0].Since != 7 {
			mt.Fatalf("stances = %+v, error = %v", got, err)
		}
		cmd := mt.GetStartedEvent().Command
		values, err := cmd.Lookup("filter", "_id", "$in").Array().Values()
		if err != nil || len(values) != 2 || values[0].StringValue() != "BTCUSDT" || values[1].StringValue() != "NVDA" {
			mt.Fatalf("registry filter = %v, error = %v", values, err)
		}
		if cmd.Lookup("projection", "equity", "$arrayElemAt", "1").AsInt64() != -1 {
			mt.Fatalf("projection = %v", cmd.Lookup("projection"))
		}
	})
}
