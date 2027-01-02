package database

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/chenak/hackernews/graph/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

const before = 1_000.0

// own is a holding as it is stored, with more fields when they are given.
func own(symbol string, units float64, source string, more ...bson.E) bson.D {
	return append(bson.D{{Key: "_id", Value: symbol}, {Key: "units", Value: units}, {Key: "taken", Value: units}, {Key: "price", Value: 50.0},
		{Key: "currency", Value: "USD"}, {Key: "source", Value: source}, {Key: "addedAt", Value: before}, {Key: "unitsAt", Value: before}}, more...)
}

func view(symbol string, addedAt, held, part float64) bson.D {
	reason := "line"
	if part == 1 {
		reason = "own"
	}
	return bson.D{{Key: "_id", Value: symbol}, {Key: "addedAt", Value: int64(addedAt)}, {Key: "held", Value: held},
		{Key: "part", Value: part}, {Key: "reason", Value: reason}}
}

func entry(symbol string, units, price float64, currency string) *model.HoldingInput {
	return &model.HoldingInput{Symbol: symbol, Units: units, Price: price, Currency: currency}
}

// ledger replays a change: what is recorded, then the commands that write and
// the holdings read again.
func ledger(holdings, views bson.D, writes int) []bson.D {
	replies := []bson.D{holdings, views}
	for range writes {
		replies = append(replies, mtest.CreateSuccessResponse(bson.E{Key: "n", Value: 1}))
	}
	return append(replies, holdings, views)
}

// written returns the documents saved and the symbols deleted.
func written(mt *mtest.T) (saved map[string]bson.Raw, deleted []string) {
	saved = map[string]bson.Raw{}
	for _, e := range mt.GetAllStartedEvents() {
		list := map[string]string{"update": "updates", "delete": "deletes"}[e.CommandName]
		if list == "" {
			continue
		}
		values, err := e.Command.Lookup(list).Array().Values()
		if err != nil {
			mt.Fatal(err)
		}
		for _, v := range values {
			id := v.Document().Lookup("q", "_id").StringValue()
			if e.CommandName == "update" {
				saved[id] = v.Document().Lookup("u").Document()
			} else {
				deleted = append(deleted, id)
			}
		}
	}
	return saved, deleted
}

func TestHoldingsShowOnlyTheirOwnView(t *testing.T) {
	replies := []bson.D{
		found(own("BTCUSDT", 1, "hand"), own("NVDA", 5, "hand"), own("TSLA", 2, "hand")),
		found(view("BTCUSDT", before, 1, 1), view("NVDA", before-1, 9, 1)),
	}
	runMocked(t, "joined", replies, func(mt *mtest.T, s *Store) {
		got, err := s.OwnerHoldings().Holdings(context.Background())
		if err != nil || len(got) != 3 {
			mt.Fatalf("holdings = %v, err = %v", got, err)
		}
		if got[0].Live == nil || got[1].Live != nil || got[2].Live != nil {
			mt.Errorf("views = %v, %v, %v; want only the first", got[0].Live, got[1].Live, got[2].Live)
		}
	})
}

func TestStoreRetainsTheHoldingsFacade(t *testing.T) {
	runMocked(t, "delegates to owner holdings", []bson.D{found(own("NVDA", 5, "hand")), found()}, func(mt *mtest.T, s *Store) {
		got, err := s.Holdings(context.Background())
		if err != nil || len(got) != 1 || got[0].Symbol != "NVDA" {
			mt.Fatalf("holdings = %v, err = %v", got, err)
		}
	})
}

func TestSetHoldingStartsTheRuleOnlyForAnotherAmount(t *testing.T) {
	// Of each the owner recorded 10. The rule has sold half of the NVDA since and has not touched the BTC.
	holdings := found(own("BTCUSDT", 10, "hand"), own("NVDA", 10, "hand"))
	views := found(view("BTCUSDT", before, 10, 1), view("NVDA", before, 5, 0.5))
	for _, tt := range []struct {
		name      string
		in        *model.HoldingInput
		wantTaken float64
		restarts  bool
	}{
		{"sold half as told", entry("NVDA", 5.1, 60, "CAD"), 10, false},
		{"bought more", entry("NVDA", 8, 60, "CAD"), 8, true},
		{"did not follow the sale", entry("NVDA", 10, 60, "CAD"), 10, true},
		{"bought a little before the rule traded", entry("BTCUSDT", 10.2, 60, "CAD"), 10.2, false},
		{"an asset nothing follows yet", entry("SPCX", 0.5, 60, "CAD"), 0.5, true},
	} {
		runMocked(t, tt.name, ledger(holdings, views, 1), func(mt *mtest.T, s *Store) {
			if _, err := s.OwnerHoldings().SetHolding(context.Background(), *tt.in); err != nil {
				mt.Fatal(err)
			}
			saved, deleted := written(mt)
			doc := saved[tt.in.Symbol]
			if len(saved) != 1 || len(deleted) != 0 || doc.Lookup("price").Double() != 60 || doc.Lookup("currency").StringValue() != "CAD" {
				mt.Fatalf("saved %v, deleted %v", saved, deleted)
			}
			if units, taken := doc.Lookup("units").Double(), doc.Lookup("taken").Double(); units != tt.in.Units || taken != tt.wantTaken {
				mt.Errorf("units = %v and %v for the rule, want %v and %v", units, taken, tt.in.Units, tt.wantTaken)
			}
			if added := doc.Lookup("addedAt").Double(); (added != before) != tt.restarts {
				mt.Errorf("addedAt = %v, want a new time = %t", added, tt.restarts)
			}
		})
	}
}

func TestSetHoldingWithNothingLeft(t *testing.T) {
	// The rule still holds the BTC and has sold the NVDA. It has not looked at the TSLA yet.
	holdings := found(own("BTCUSDT", 1, "hand"), own("NVDA", 10, "wealthsimple"), own("TSLA", 2, "hand"))
	views := found(view("BTCUSDT", before, 1, 1), view("NVDA", before, 0, 0))
	for _, tt := range []struct {
		symbol string
		stays  bool
	}{{"BTCUSDT", false}, {"NVDA", true}, {"TSLA", false}} {
		runMocked(t, tt.symbol, ledger(holdings, views, 1), func(mt *mtest.T, s *Store) {
			if _, err := s.OwnerHoldings().SetHolding(context.Background(), *entry(tt.symbol, 0, 50, "USD")); err != nil {
				mt.Fatal(err)
			}
			saved, deleted := written(mt)
			if !tt.stays {
				if len(saved) != 0 || !slices.Equal(deleted, []string{tt.symbol}) {
					mt.Errorf("saved %v, deleted %v; want it deleted", saved, deleted)
				}
				return
			}
			units, at := saved[tt.symbol].Lookup("$set", "units").Double(), saved[tt.symbol].Lookup("$set", "unitsAt").Double()
			if len(saved) != 1 || len(deleted) != 0 || units != 0 || at == before {
				mt.Errorf("saved %v, deleted %v; want it kept with 0 units from now on", saved, deleted)
			}
		})
	}
	runMocked(t, "not held", ledger(holdings, views, 0), func(mt *mtest.T, s *Store) {
		if _, err := s.OwnerHoldings().SetHolding(context.Background(), *entry("ETHUSDT", 0, 50, "USD")); err == nil {
			mt.Error("a sale of nothing was accepted")
		}
	})
}

func TestImportHoldingsReplacesTheLastReport(t *testing.T) {
	holdings := found(own("AMD", 3, "wealthsimple"), own("BTCUSDT", 1, "hand"), own("ETHUSDT", 2, "wealthsimple"), own("NVDA", 5, "wealthsimple"))
	// The rule sold the ETH, so a report without it is expected.
	views := found(view("AMD", before, 3, 1), view("ETHUSDT", before, 0, 0), view("NVDA", before, 5, 1))
	runMocked(t, "second report", ledger(holdings, views, 3), func(mt *mtest.T, s *Store) {
		report := []*model.HoldingInput{entry("NVDA", 5, 70, "USD"), entry("TSLA", 1, 300, "USD")}
		if _, err := s.OwnerHoldings().ImportHoldings(context.Background(), report, nil); err != nil {
			mt.Fatal(err)
		}
		saved, deleted := written(mt)
		if len(saved) != 3 || saved["TSLA"].Lookup("source").StringValue() != "wealthsimple" || !slices.Equal(deleted, []string{"AMD"}) {
			mt.Fatalf("saved %v, deleted %v; want ETH, NVDA and TSLA saved and AMD deleted", saved, deleted)
		}
		if left := saved["ETHUSDT"].Lookup("$set", "units").Double(); left != 0 {
			mt.Errorf("the ETH sold with the rule still has %v units", left)
		}
	})
}

func TestRecordingAgainKeepsWhatIsKnown(t *testing.T) {
	list := []bson.E{{Key: "paidCad", Value: 700.0}, {Key: "trades", Value: bson.A{trade(day(3), 10, 500)}},
		{Key: "tradesFrom", Value: day(1)}, {Key: "tradesUntil", Value: day(9)}}
	typed := []bson.E{{Key: "trades", Value: bson.A{trade(day(3), 10, 500)}}}
	setHolding := func(s *Store, e *model.HoldingInput) error {
		_, err := s.OwnerHoldings().SetHolding(context.Background(), *e)
		return err
	}
	importHoldings := func(s *Store, e *model.HoldingInput) error {
		_, err := s.OwnerHoldings().ImportHoldings(context.Background(), []*model.HoldingInput{e}, nil)
		return err
	}
	on, paid := day(5), 710.0
	dated, costly := entry("NVDA", 10, 50, "USD"), entry("NVDA", 10, 50, "USD")
	dated.BoughtOn, costly.PaidCad = &on, &paid

	for _, tt := range []struct {
		name     string
		known    []bson.E
		save     func(*Store, *model.HoldingInput) error
		in       *model.HoldingInput
		wantDay  float64 // Of the only trade, 0 for none.
		wantFrom float64 // The first day of the list, 0 for none.
		wantPaid float64
		moved    bool // The amount or its day is another one.
	}{
		{"the same report", list, importHoldings, costly, day(3), day(1), 710, false},
		{"a report with more units", list, importHoldings, entry("NVDA", 12, 50, "USD"), day(3), day(1), 0, true},
		{"the form with a list", list, setHolding, entry("NVDA", 10, 50, "USD"), day(3), day(1), 700, false},
		{"the form with rounded numbers", list, setHolding, entry("NVDA", 10.0000001, 49.9999999, "USD"), day(3), day(1), 700, false},
		{"the form with another price", list, setHolding, entry("NVDA", 10, 60, "USD"), day(3), day(1), 0, false},
		{"a day typed over a list", list, setHolding, dated, day(5), 0, 700, true},
		{"a report after a typed day", typed, importHoldings, costly, day(3), 0, 710, false},
		{"a typed day taken out", typed, setHolding, entry("NVDA", 10, 50, "USD"), 0, 0, 0, false},
	} {
		holdings, views := found(own("NVDA", 10, "wealthsimple", tt.known...)), found(view("NVDA", before, 10, 1))
		runMocked(t, tt.name, ledger(holdings, views, 1), func(mt *mtest.T, s *Store) {
			if err := tt.save(s, tt.in); err != nil {
				mt.Fatal(err)
			}
			saved, _ := written(mt)
			var got model.Holding
			if err := bson.Unmarshal(saved["NVDA"], &got); err != nil {
				mt.Fatal(err)
			}
			bought := 0.0
			if len(got.Trades) == 1 {
				bought = got.Trades[0].Day
			}
			if bought != tt.wantDay || orZero(got.TradesFrom) != tt.wantFrom || orZero(got.PaidCad) != tt.wantPaid {
				mt.Errorf("bought %v, list from %v, paid %v; want %v, %v, %v", bought, orZero(got.TradesFrom), orZero(got.PaidCad),
					tt.wantDay, tt.wantFrom, tt.wantPaid)
			}
			if (got.UnitsAt != before) != tt.moved {
				mt.Errorf("unitsAt = %v, want a new time = %t", got.UnitsAt, tt.moved)
			}
			if got.Source != "wealthsimple" {
				mt.Errorf("source = %q, so the next report would not take it off", got.Source)
			}
		})
	}
}

func TestImportHoldingsCountsFromTheDayOfTheReport(t *testing.T) {
	report := []*model.HoldingInput{entry("NVDA", 12, 50, "USD")}
	replies := ledger(found(own("NVDA", 10, "wealthsimple")), found(view("NVDA", before, 10, 1)), 1)
	runMocked(t, "an old one", replies, func(mt *mtest.T, s *Store) {
		made := day(7) + 5000
		if _, err := s.OwnerHoldings().ImportHoldings(context.Background(), report, &made); err != nil {
			mt.Fatal(err)
		}
		if saved, _ := written(mt); saved["NVDA"].Lookup("unitsAt").Double() != made {
			mt.Errorf("saved %v, want unitsAt %v", saved, made)
		}
	})
	runMocked(t, "one from the future", ledger(found(), found(), 0), func(mt *mtest.T, s *Store) {
		made := float64(time.Now().UnixMilli() + 2*dayMs)
		if _, err := s.OwnerHoldings().ImportHoldings(context.Background(), report, &made); err == nil {
			mt.Error("the report was accepted")
		}
	})
}

func orZero(x *float64) float64 {
	if x == nil {
		return 0
	}
	return *x
}

func TestInvalidHoldingsChangeNothing(t *testing.T) {
	good := entry("NVDA", 1, 1, "USD")
	free, midday := entry("TSLA", 1, 1, "USD"), entry("TSLA", 1, 1, "USD")
	none, noon := 0.0, day(1)+1
	free.PaidCad, midday.BoughtOn = &none, &noon
	for _, tt := range []struct {
		name   string
		report []*model.HoldingInput
	}{
		{"no symbol", []*model.HoldingInput{good, entry("", 1, 1, "USD")}},
		{"not a ticker", []*model.HoldingInput{good, entry("$where.x", 1, 1, "USD")}},
		{"no units", []*model.HoldingInput{good, entry("TSLA", 0, 1, "USD")}},
		{"negative price", []*model.HoldingInput{good, entry("TSLA", 1, -1, "USD")}},
		{"huge amount", []*model.HoldingInput{good, entry("TSLA", 1e300, 1, "USD")}},
		{"other currency", []*model.HoldingInput{good, entry("TSLA", 1, 1, "EUR")}},
		{"nothing paid", []*model.HoldingInput{good, free}},
		{"not a day", []*model.HoldingInput{good, midday}},
		{"asset listed twice", []*model.HoldingInput{good, good}},
		{"empty report", nil},
		{"too many entries", slices.Repeat([]*model.HoldingInput{good}, MaxHoldings+1)},
	} {
		runMocked(t, tt.name, ledger(found(), found(), 0), func(mt *mtest.T, s *Store) {
			if _, err := s.OwnerHoldings().ImportHoldings(context.Background(), tt.report, nil); err == nil {
				mt.Error("the report was accepted")
			}
			if saved, deleted := written(mt); len(saved)+len(deleted) != 0 {
				mt.Errorf("saved %v, deleted %v", saved, deleted)
			}
		})
	}
}
