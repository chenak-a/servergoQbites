package database

import (
	"context"
	"errors"
	"slices"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

// runMocked runs a subtest against the driver's in-memory mock, which replays
// the given replies in order. No server is contacted.
func runMocked(t *testing.T, name string, replies []bson.D, check func(mt *mtest.T, s *Store)) {
	t.Helper()
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run(name, func(mt *mtest.T) {
		mt.AddMockResponses(replies...)
		check(mt, &Store{market: mt.DB, desk: mt.DB})
	})
}

func found(docs ...bson.D) bson.D {
	return mtest.CreateCursorResponse(0, "test.coll", mtest.FirstBatch, docs...)
}

func bar(openTime float64) bson.D { return bson.D{{Key: openTimeField, Value: openTime}} }

var btc = found(bson.D{
	{Key: "name", Value: "BTCUSDT"},
	{Key: "projection", Value: 12.5},
	{Key: "TimeFrame", Value: bson.D{
		{Key: "heur", Value: "4h"}, {Key: "dataid", Value: "btc_candles"}, {Key: "botid", Value: "btc_bot"},
	}},
	{Key: "gainlose", Value: bson.D{{Key: "24h", Value: 1.0}, {Key: "1w", Value: 2.0}, {Key: "1M", Value: 3.0}}},
})

// lastFind returns the most recent find command sent to the mock.
func lastFind(mt *mtest.T) bson.Raw {
	mt.Helper()
	events := mt.GetAllStartedEvents()
	if len(events) == 0 || events[len(events)-1].CommandName != "find" {
		mt.Fatal("the last command was not a find")
	}
	return events[len(events)-1].Command
}

func TestCandlesPaging(t *testing.T) {
	before := 400.0
	tests := []struct {
		name        string
		before      *float64
		page        []bson.D // newest first, as the query asks for
		wantTimes   []float64
		wantHasMore bool
	}{
		{"older bars remain", nil, []bson.D{bar(500), bar(400), bar(300)}, []float64{300, 400, 500}, true},
		{"page reaches the oldest bar", &before, []bson.D{bar(300), bar(200), bar(100)}, []float64{100, 200, 300}, false},
		{"nothing before the oldest bar", &before, nil, nil, false},
	}
	for _, tt := range tests {
		replies := []bson.D{btc, found(bar(100)), found(tt.page...)}
		runMocked(t, tt.name, replies, func(mt *mtest.T, s *Store) {
			page, err := s.Candles(context.Background(), "BTCUSDT", tt.before, 3)
			if err != nil {
				mt.Fatal(err)
			}
			var times []float64
			for _, c := range page.Data {
				times = append(times, c.Hcl.Opentime)
			}
			if !slices.Equal(times, tt.wantTimes) || page.Data == nil {
				mt.Errorf("open times = %v (nil = %t), want %v", times, page.Data == nil, tt.wantTimes)
			}
			if page.HasMore != tt.wantHasMore || page.Earliest != 100 {
				mt.Errorf("hasMore = %t, earliest = %v; want %t, 100", page.HasMore, page.Earliest, tt.wantHasMore)
			}

			cmd := lastFind(mt)
			if coll := cmd.Lookup("find").StringValue(); coll != "btc_candles" {
				mt.Errorf("read collection %q", coll)
			}
			if dir := cmd.Lookup("sort", openTimeField).AsInt64(); dir != -1 {
				mt.Errorf("sort direction = %d, want newest first", dir)
			}
			lt, err := cmd.LookupErr("filter", openTimeField, "$lt")
			if (err == nil) != (tt.before != nil) || err == nil && lt.Double() != *tt.before {
				mt.Errorf("filter = %v, want before = %v", cmd.Lookup("filter"), tt.before)
			}
		})
	}
}

func TestCandlesClampsTheLimitItSends(t *testing.T) {
	for _, tt := range []struct {
		name      string
		requested int
		want      int64
	}{
		{"negative", -1, DefaultCandleLimit},
		{"zero", 0, DefaultCandleLimit},
		{"in range", 8, 8},
		{"over the cap", MaxCandleLimit + 1, MaxCandleLimit},
	} {
		runMocked(t, tt.name, []bson.D{btc, found(bar(1)), found(bar(1))}, func(mt *mtest.T, s *Store) {
			if _, err := s.Candles(context.Background(), "BTCUSDT", nil, tt.requested); err != nil {
				mt.Fatal(err)
			}
			if got := lastFind(mt).Lookup("limit").AsInt64(); got != tt.want {
				mt.Errorf("limit sent = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCandlesOfAnAssetWithoutBars(t *testing.T) {
	runMocked(t, "empty collection", []bson.D{btc, found()}, func(mt *mtest.T, s *Store) {
		page, err := s.Candles(context.Background(), "BTCUSDT", nil, 10)
		if err != nil || page.Data == nil || len(page.Data) != 0 || page.HasMore {
			mt.Fatalf("page = %+v, err = %v; want an empty non-nil page", page, err)
		}
	})
}

func TestUnknownNamesAreNotFound(t *testing.T) {
	ctx := context.Background()
	for name, call := range map[string]func(*Store) error{
		"crypto":     func(s *Store) error { _, err := s.Data(ctx, "NOPE"); return err },
		"cryptoMeta": func(s *Store) error { _, err := s.CryptoMeta(ctx, "NOPE"); return err },
		"candles":    func(s *Store) error { _, err := s.Candles(ctx, "NOPE", nil, 1); return err },
		"bot":        func(s *Store) error { _, err := s.Bot(ctx, "NOPE"); return err },
		"user":       func(s *Store) error { _, err := s.User(ctx, "NOPE"); return err },
	} {
		runMocked(t, name, []bson.D{found()}, func(mt *mtest.T, s *Store) {
			if err := call(s); !errors.Is(err, ErrNotFound) {
				mt.Errorf("err = %v, want ErrNotFound", err)
			}
		})
	}
}

func TestDatabaseErrorsAreNotReportedAsNotFound(t *testing.T) {
	failure := mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Name: "Unauthorized", Message: "denied"})
	runMocked(t, "unauthorized", []bson.D{failure}, func(mt *mtest.T, s *Store) {
		if _, err := s.Bot(context.Background(), "BTCUSDT"); err == nil || errors.Is(err, ErrNotFound) {
			mt.Errorf("err = %v, want the server's error", err)
		}
	})
}

func TestDataCombinesMetadataAndCandles(t *testing.T) {
	replies := []bson.D{btc, btc, found(bar(100)), found(bar(200), bar(100))}
	runMocked(t, "crypto", replies, func(mt *mtest.T, s *Store) {
		c, err := s.Data(context.Background(), "BTCUSDT")
		if err != nil {
			mt.Fatal(err)
		}
		if c.Name != "BTCUSDT" || c.Time != "4h" || c.Projection != 12.5 {
			mt.Errorf("metadata not mapped: %+v", c)
		}
		if g := c.Gainlose; g.D != 1 || g.W != 2 || g.M != 3 {
			mt.Errorf("gain/loss periods mixed up: %+v", g)
		}
		if len(c.Data) != 2 || c.Data[0].Hcl.Opentime != 100 {
			mt.Errorf("want 2 ascending candles, got %d", len(c.Data))
		}
	})
}

func TestBotIsUnknownUntilComputed(t *testing.T) {
	noBotColl := found(bson.D{
		{Key: "name", Value: "NEWUSDT"}, {Key: "TimeFrame", Value: bson.D{{Key: "dataid", Value: "new"}}},
	})
	for name, replies := range map[string][]bson.D{
		"no bot collection registered": {noBotColl},
		"bot document not written yet": {btc, found()},
	} {
		runMocked(t, name, replies, func(mt *mtest.T, s *Store) {
			bot, err := s.Bot(context.Background(), "BTCUSDT")
			if err != nil || bot.Stance != stanceUnknown {
				mt.Fatalf("bot = %+v, err = %v; want stance UNKNOWN", bot, err)
			}
		})
	}
	runMocked(t, "computed", []bson.D{btc, found(bson.D{{Key: "stance", Value: "CASH"}})}, func(mt *mtest.T, s *Store) {
		if bot, err := s.Bot(context.Background(), "BTCUSDT"); err != nil || bot.Stance != "CASH" {
			mt.Fatalf("bot = %+v, err = %v; want stance CASH", bot, err)
		}
	})
}

func distinct(names ...any) bson.D {
	return mtest.CreateSuccessResponse(bson.E{Key: "values", Value: append(bson.A{}, names...)})
}

func TestListSymbolsSplitsAndSorts(t *testing.T) {
	replies := []bson.D{distinct(), distinct("SPY", "ETHUSDT", "", nil, "AAPL", "BTCUSDT")}
	runMocked(t, "mixed", replies, func(mt *mtest.T, s *Store) {
		crypto, stocks, err := s.ListSymbols(context.Background())
		if err != nil {
			mt.Fatal(err)
		}
		if !slices.Equal(crypto, []string{"BTCUSDT", "ETHUSDT"}) || !slices.Equal(stocks, []string{"AAPL", "SPY"}) {
			mt.Errorf("crypto = %v, stocks = %v", crypto, stocks)
		}
	})
}

func TestListSymbolsShowsOnlyWhatIsHeld(t *testing.T) {
	for _, tt := range []struct {
		name  string
		held  bson.D
		names int
	}{
		{"nothing held", distinct(), 0},
		{"two held", distinct("BTCUSDT", "ANT"), 2},
	} {
		runMocked(t, tt.name, []bson.D{tt.held, distinct("BTCUSDT")}, func(mt *mtest.T, s *Store) {
			if _, _, err := s.ListSymbols(context.Background()); err != nil {
				mt.Fatal(err)
			}
			events := mt.GetAllStartedEvents()
			asked, err := events[len(events)-1].Command.LookupErr("query", "name", "$in")
			if (err == nil) != (tt.names > 0) {
				mt.Fatalf("asked for %v, want a list = %t", asked, tt.names > 0)
			}
			if err == nil {
				if names, _ := asked.Array().Values(); len(names) != tt.names {
					mt.Errorf("asked for %v, want %d names", names, tt.names)
				}
			}
		})
	}
}

func TestIsCrypto(t *testing.T) {
	for name, want := range map[string]bool{
		"BTCUSDT": true, "AAPL": false, "USDT": false, "USDTBTC": false, "btcusdt": false, "": false,
	} {
		if got := isCrypto(name); got != want {
			t.Errorf("isCrypto(%q) = %t, want %t", name, got, want)
		}
	}
}
