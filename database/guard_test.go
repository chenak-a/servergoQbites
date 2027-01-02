package database

import (
	"context"
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

const (
	dayMs       = 86_400_000
	guardID     = "guard"
	portfolioID = "portfolio"
	guardFresh  = 2 * time.Minute
)

// accounts replies to the question whether the bot runs the owner's portfolio.
func accounts(portfolios int) bson.D {
	return found(bson.D{{Key: "n", Value: portfolios}})
}

func TestGuardAccount(t *testing.T) {
	account := func(updated time.Time) []bson.D {
		return []bson.D{accounts(0), found(bson.D{
			{Key: "_id", Value: "guard"}, {Key: "updatedAt", Value: updated.UnixMilli()}, {Key: "equity", Value: 9_917.5},
			{Key: "positions", Value: bson.A{
				bson.D{{Key: "symbol", Value: "BTCUSDT"}, {Key: "gain", Value: -0.02}, {Key: "dip", Value: bson.D{{Key: "value", Value: 2_960.0}}}},
				bson.D{{Key: "symbol", Value: "NVDA"}, {Key: "gain", Value: nil}, {Key: "dip", Value: nil}},
			}},
			{Key: "lines", Value: bson.D{{Key: "bitcoin", Value: bson.D{{Key: "sellAt", Value: 67_352.0}, {Key: "since", Value: int64(5)}}}}},
			{Key: "usdcad", Value: nil},
		})}
	}
	runMocked(t, "running", account(time.Now()), func(mt *mtest.T, s *Store) {
		got, err := s.GuardAccount(context.Background())
		if err != nil || got == nil {
			mt.Fatalf("account = %+v, err = %v", got, err)
		}
		btc, nvda := got.Positions[0], got.Positions[1]
		if got.Stale || got.Equity != 9_917.5 || *btc.Gain != -0.02 || btc.Dip.Value != 2_960 || got.Lines.Bitcoin.SellAt != 67_352 {
			mt.Errorf("account not mapped: %+v", got)
		}
		if nvda.Gain != nil || nvda.Dip != nil || got.Usdcad != nil {
			mt.Errorf("missing values must stay null: %+v", nvda)
		}
		if got.Own || lastFind(mt).Lookup("filter", "_id").StringValue() != guardID {
			mt.Errorf("own = %t, want the practice money", got.Own)
		}
	})
	runMocked(t, "with holdings", []bson.D{accounts(1), found(bson.D{{Key: "equity", Value: 5.0}})}, func(mt *mtest.T, s *Store) {
		got, err := s.GuardAccount(context.Background())
		if err != nil || !got.Own || lastFind(mt).Lookup("filter", "_id").StringValue() != portfolioID {
			mt.Errorf("account = %+v, err = %v; want the owner's portfolio", got, err)
		}
	})
	runMocked(t, "stopped", account(time.Now().Add(-guardFresh-time.Second)), func(mt *mtest.T, s *Store) {
		if got, err := s.GuardAccount(context.Background()); err != nil || !got.Stale {
			mt.Errorf("a stopped bot looks live: %+v, %v", got, err)
		}
	})
	runMocked(t, "never ran", []bson.D{accounts(0), found()}, func(mt *mtest.T, s *Store) {
		if got, err := s.GuardAccount(context.Background()); got != nil || err != nil {
			mt.Errorf("account = %+v, err = %v; want neither", got, err)
		}
	})
}

func TestFallGuard(t *testing.T) {
	runMocked(t, "unknown asset", []bson.D{found()}, func(mt *mtest.T, s *Store) {
		if _, err := s.FallGuard(context.Background(), "NOPE"); !errors.Is(err, ErrNotFound) {
			mt.Errorf("err = %v, want not found", err)
		}
	})
	runMocked(t, "a new coin waits for its first run", []bson.D{btc, found()}, func(mt *mtest.T, s *Store) {
		if got, err := s.FallGuard(context.Background(), "BTCUSDT"); got != nil || err != nil {
			mt.Errorf("panel = %+v, err = %v; want neither", got, err)
		}
	})
	runMocked(t, "computed", []bson.D{btc, found(bson.D{
		{Key: "_id", Value: "BTCUSDT"}, {Key: "part", Value: bson.A{1.0, 0.0}}, {Key: "keepUntil", Value: nil},
		{Key: "trades", Value: bson.A{bson.D{{Key: "side", Value: "buy"}, {Key: "t", Value: int64(7)}, {Key: "reason", Value: "zbuy"}}}},
	})}, func(mt *mtest.T, s *Store) {
		got, err := s.FallGuard(context.Background(), "BTCUSDT")
		if err != nil || len(got.Part) != 2 || got.Trades[0].T != 7 || got.Trades[0].Reason != "zbuy" || got.KeepUntil != nil {
			mt.Errorf("panel = %+v, err = %v", got, err)
		}
	})
}

func TestGuardStances(t *testing.T) {
	registered := distinct("TSLA", "BTCUSDT")
	computed := found(bson.D{{Key: "_id", Value: "BTCUSDT"}, {Key: "part", Value: 1.0}, {Key: "since", Value: int64(7)}, {Key: "keepUntil", Value: nil}})
	runMocked(t, "only what is registered, without the history", []bson.D{distinct(), registered, computed}, func(mt *mtest.T, s *Store) {
		got, err := s.GuardStances(context.Background())
		if err != nil || len(got) != 1 || got[0].Symbol != "BTCUSDT" || got[0].Part != 1 || *got[0].Since != 7 || got[0].KeepUntil != nil {
			mt.Fatalf("stances = %+v, err = %v", got, err)
		}
		cmd := lastFind(mt)
		if asked, err := cmd.Lookup("filter", "_id", "$in").Array().Values(); err != nil || len(asked) != 2 {
			mt.Errorf("asked for %v, err = %v; want the 2 registered assets", asked, err)
		}
		for _, history := range []string{"t", "trades"} {
			if _, err := cmd.LookupErr("projection", history); err == nil {
				mt.Errorf("%s was read as a whole", history)
			}
		}
		if last := cmd.Lookup("projection", "equity", "$arrayElemAt", "1").AsInt64(); last != -1 {
			mt.Errorf("equity is taken at %d, want the last day", last)
		}
	})
}

func TestGuardCurve(t *testing.T) {
	since := 200.0
	points := found(bson.D{{Key: "_id", Value: int64(200)}, {Key: "equity", Value: 9.0}, {Key: "hold", Value: 8.0}})
	runMocked(t, "from a time on", []bson.D{accounts(1), points}, func(mt *mtest.T, s *Store) {
		got, err := s.GuardCurve(context.Background(), &since)
		if err != nil || len(got) != 1 || got[0].T != 200 || got[0].Hold != 8 {
			mt.Fatalf("points = %+v, err = %v", got, err)
		}
		cmd := lastFind(mt)
		if cmd.Lookup("find").StringValue() != "paperbot_curve_portfolio" || cmd.Lookup("filter", "_id", "$gte").Double() != since || cmd.Lookup("sort", "_id").AsInt64() != 1 || cmd.Lookup("limit").AsInt64() != MaxGuardPoints {
			mt.Errorf("asked for %v", cmd)
		}
	})
	runMocked(t, "nothing yet", []bson.D{accounts(0), found()}, func(mt *mtest.T, s *Store) {
		if got, err := s.GuardCurve(context.Background(), nil); err != nil || got == nil || len(got) != 0 {
			mt.Errorf("points = %v, err = %v; want an empty list", got, err)
		}
	})
}

func TestDollarRates(t *testing.T) {
	// Days 3 to 5 have no usable rate and day 6 has no entry. The day that began now
	// is still running, and the one after it has no rate at all.
	now := time.Now().UnixMilli()
	stored := found(bson.D{
		{Key: "day", Value: bson.A{1 * dayMs, 2 * dayMs, 3 * dayMs, 4 * dayMs, 5 * dayMs, 7 * dayMs, now, now + dayMs}},
		{Key: "close", Value: bson.A{1.1, 1.2, math.NaN(), math.Inf(1), 0.0, 1.4, 1.5}},
	})
	from := func(day float64) *float64 { day *= dayMs; return &day }
	for _, tt := range []struct {
		name  string
		since *float64
		days  []float64
		cad   []float64
	}{
		{"every day", nil, []float64{1 * dayMs, 2 * dayMs, 7 * dayMs}, []float64{1.1, 1.2, 1.4}},
		{"from a day with an entry", from(2), []float64{1 * dayMs, 2 * dayMs, 7 * dayMs}, []float64{1.1, 1.2, 1.4}},
		{"from a day without one", from(6), []float64{2 * dayMs, 7 * dayMs}, []float64{1.2, 1.4}},
		{"after the last day", from(8), []float64{7 * dayMs}, []float64{1.4}},
	} {
		runMocked(t, tt.name, []bson.D{stored}, func(mt *mtest.T, s *Store) {
			got, err := s.DollarRates(context.Background(), tt.since)
			if err != nil || got == nil || !slices.Equal(got.T, tt.days) || !slices.Equal(got.Cad, tt.cad) {
				mt.Errorf("rates = %+v, err = %v; want %v on %v", got, err, tt.cad, tt.days)
			}
			if cmd := lastFind(mt); cmd.Lookup("find").StringValue() != "rule_inputs" || cmd.Lookup("filter", "_id").StringValue() != "CAD=X" {
				mt.Errorf("asked for %v", cmd)
			}
		})
	}
	for name, reply := range map[string]bson.D{
		"never stored":        found(),
		"stored without days": found(bson.D{{Key: "day", Value: bson.A{}}, {Key: "close", Value: bson.A{}}}),
	} {
		runMocked(t, name, []bson.D{reply}, func(mt *mtest.T, s *Store) {
			if got, err := s.DollarRates(context.Background(), nil); got != nil || err != nil {
				mt.Errorf("rates = %+v, err = %v; want neither", got, err)
			}
		})
	}
}
