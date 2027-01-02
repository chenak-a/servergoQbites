package database

import (
	"context"
	"testing"
	"time"

	"github.com/chenak/hackernews/graph/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

// day is a day of 2024, counted from January 1.
func day(n int) float64 {
	return float64(time.Date(2024, 1, n, 0, 0, 0, 0, time.UTC).UnixMilli())
}

func trade(day, units, money float64) bson.D {
	return bson.D{{Key: "day", Value: day}, {Key: "units", Value: units}, {Key: "money", Value: money},
		{Key: "currency", Value: "USD"}, {Key: "given", Value: false}}
}

func sent(day, units, money float64) *model.HoldingTradeInput {
	return &model.HoldingTradeInput{Day: day, Units: units, Money: money, Currency: "USD"}
}

func list(symbol string, trades ...*model.HoldingTradeInput) *model.AssetTradesInput {
	return &model.AssetTradesInput{Symbol: symbol, Trades: trades}
}

func TestImportTradesAddsUpTheLists(t *testing.T) {
	known := func(from, until float64, trades ...any) []bson.E {
		return []bson.E{{Key: "trades", Value: bson.A(trades)}, {Key: "tradesFrom", Value: from}, {Key: "tradesUntil", Value: until}}
	}
	typed := []bson.E{{Key: "trades", Value: bson.A{trade(day(3), 7, 70)}}}
	bought := sent(day(120), 2, 20)
	for _, tt := range []struct {
		name        string
		known       []bson.E
		from, until float64
		sent        []*model.HoldingTradeInput
		want        map[float64]float64 // Units by day.
		wantFrom    float64
		wantUntil   float64
	}{
		{"the first list", nil, day(100), day(130), []*model.HoldingTradeInput{bought}, map[float64]float64{day(120): 2}, day(100), day(130)},
		{"the same days again", known(day(100), day(130), trade(day(120), 9, 90)), day(100), day(130), []*model.HoldingTradeInput{bought},
			map[float64]float64{day(120): 2}, day(100), day(130)},
		{"the days before", known(day(131), day(200), trade(day(150), 4, 40)), day(100), day(130), []*model.HoldingTradeInput{bought},
			map[float64]float64{day(120): 2, day(150): 4}, day(100), day(200)},
		{"days in the middle", known(day(1), day(200), trade(day(110), 4, 40), trade(day(99), 5, 50)), day(100), day(130), []*model.HoldingTradeInput{bought},
			map[float64]float64{day(99): 5, day(120): 2}, day(1), day(200)},
		{"months missing between", known(day(300), day(330), trade(day(310), 4, 40)), day(100), day(130), []*model.HoldingTradeInput{bought},
			map[float64]float64{day(120): 2, day(310): 4}, day(300), day(330)},
		{"a day typed in", typed, day(100), day(130), []*model.HoldingTradeInput{bought}, map[float64]float64{day(120): 2}, day(100), day(130)},
	} {
		runMocked(t, tt.name, ledger(found(own("NVDA", 2, "hand", tt.known...)), found(), 1), func(mt *mtest.T, s *Store) {
			if _, err := s.OwnerHoldings().ImportTrades(context.Background(), tt.from, tt.until, []*model.AssetTradesInput{list("NVDA", tt.sent...)}); err != nil {
				mt.Fatal(err)
			}
			saved, _ := written(mt)
			var got model.Holding
			if err := bson.Unmarshal(saved["NVDA"].Lookup("$set").Document(), &got); err != nil {
				mt.Fatal(err)
			}
			units := map[float64]float64{}
			for _, trade := range got.Trades {
				units[trade.Day] += trade.Units
			}
			for day, want := range tt.want {
				if units[day] != want {
					mt.Errorf("units by day = %v, want %v", units, tt.want)
				}
			}
			if len(units) != len(tt.want) || orZero(got.TradesFrom) != tt.wantFrom || orZero(got.TradesUntil) != tt.wantUntil {
				mt.Errorf("units by day = %v from %v until %v, want %v from %v until %v", units, orZero(got.TradesFrom), orZero(got.TradesUntil),
					tt.want, tt.wantFrom, tt.wantUntil)
			}
		})
	}

}

func TestImportTradesWithoutTrades(t *testing.T) {
	typed := bson.E{Key: "trades", Value: bson.A{trade(day(3), 7, 70)}}
	other := []bson.E{{Key: "trades", Value: bson.A{trade(day(110), 7, 70)}}, {Key: "tradesFrom", Value: day(90)}, {Key: "tradesUntil", Value: day(140)}}
	held := found(own("AMD", 7, "hand", typed), own("NVDA", 7, "hand", other...), own("TSLA", 7, "hand"))
	runMocked(t, "says only that nothing is known better", ledger(held, found(), 1), func(mt *mtest.T, s *Store) {
		if _, err := s.OwnerHoldings().ImportTrades(context.Background(), day(100), day(130), []*model.AssetTradesInput{list("AMD"), list("NVDA"), list("TSLA")}); err != nil {
			mt.Fatal(err)
		}
		if saved, _ := written(mt); len(saved) != 1 || saved["TSLA"] == nil {
			mt.Errorf("saved %v, want only that the TSLA was not traded in these days", saved)
		}
	})
}

func TestInvalidTradesChangeNothing(t *testing.T) {
	good := list("AMD", sent(day(5), 1, 10))
	euros := sent(day(5), 1, 10)
	euros.Currency = "EUR"
	tomorrow := float64(time.Now().UTC().Truncate(24*time.Hour).UnixMilli()) + 3*dayMs
	for _, tt := range []struct {
		name        string
		from, until float64
		assets      []*model.AssetTradesInput
	}{
		{"asset not held", day(1), day(9), []*model.AssetTradesInput{good, list("TSLA", sent(day(5), 1, 10))}},
		{"asset listed twice", day(1), day(9), []*model.AssetTradesInput{good, good}},
		{"trade after the list", day(1), day(9), []*model.AssetTradesInput{good, list("NVDA", sent(day(10), 1, 10))}},
		{"trade in the middle of a day", day(1), day(9), []*model.AssetTradesInput{good, list("NVDA", sent(day(5)+1, 1, 10))}},
		{"no units", day(1), day(9), []*model.AssetTradesInput{good, list("NVDA", sent(day(5), 0, 10))}},
		{"huge sale", day(1), day(9), []*model.AssetTradesInput{good, list("NVDA", sent(day(5), -1e300, 10))}},
		{"money below zero", day(1), day(9), []*model.AssetTradesInput{good, list("NVDA", sent(day(5), 1, -10))}},
		{"other currency", day(1), day(9), []*model.AssetTradesInput{good, list("NVDA", euros)}},
		{"last day before the first", day(9), day(1), []*model.AssetTradesInput{good}},
		{"a list of the future", day(1), tomorrow, []*model.AssetTradesInput{good}},
	} {
		runMocked(t, tt.name, ledger(found(own("AMD", 1, "hand"), own("NVDA", 1, "hand")), found(), 0), func(mt *mtest.T, s *Store) {
			if _, err := s.OwnerHoldings().ImportTrades(context.Background(), tt.from, tt.until, tt.assets); err == nil {
				mt.Error("the list was accepted")
			}
			if saved, _ := written(mt); len(saved) != 0 {
				mt.Errorf("saved %v", saved)
			}
		})
	}
}
