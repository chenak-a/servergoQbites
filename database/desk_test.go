package database

import (
	"context"
	"errors"
	"slices"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

// With a desk database everything of the owner is read from and written to it, and only that.
func TestDeskHasWhatBelongsToTheOwner(t *testing.T) {
	ctx, ok := context.Background(), mtest.CreateSuccessResponse(bson.E{Key: "n", Value: 1})
	for _, tt := range []struct {
		name    string
		replies []bson.D
		call    func(s *Store) error
		want    []string
	}{
		{"candles", []bson.D{btc, found(bar(1)), found(bar(1))},
			func(s *Store) error { _, err := s.MarketData().Candles(ctx, "BTCUSDT", nil, 3); return err },
			[]string{"market.btc_candles", "market.datastore"}},
		{"domain metadata", []bson.D{btc},
			func(s *Store) error { _, err := s.MarketDomain().CryptoMeta(ctx, "BTCUSDT"); return err },
			[]string{"market.datastore"}},
		{"market user", []bson.D{found()},
			func(s *Store) error {
				_, err := s.MarketData().User(ctx, "unknown")
				if errors.Is(err, ErrNotFound) {
					return nil
				}
				return err
			}, []string{"market.usercrypto"}},
		{"user capability", []bson.D{found()},
			func(s *Store) error {
				_, err := s.UserDomain().User(ctx, "unknown")
				if errors.Is(err, ErrNotFound) {
					return nil
				}
				return err
			}, []string{"market.usercrypto"}},
		{"market order book", []bson.D{found()},
			func(s *Store) error { _, err := s.MarketData().OrderBook(ctx, "BTCUSDT"); return err },
			[]string{"market.orderbook_live"}},
		{"market trade book", []bson.D{found()},
			func(s *Store) error { _, err := s.MarketData().TradeBook(ctx, "AAPL"); return err },
			[]string{"market.tradebook_live"}},
		{"Fall Guard panel", []bson.D{btc, found()},
			func(s *Store) error { _, err := s.FallGuard(ctx, "BTCUSDT"); return err },
			[]string{"market.datastore", "market.guard_panels"}},
		{"symbols", []bson.D{distinct("BTCUSDT"), distinct("BTCUSDT")},
			func(s *Store) error { _, _, err := s.MarketData().ListSymbols(ctx); return err },
			[]string{"desk.holdings", "market.datastore"}},
		{"guard stances", []bson.D{distinct(), distinct(), found()},
			func(s *Store) error { _, err := s.GuardStances(ctx); return err },
			[]string{"desk.holdings", "market.datastore", "market.guard_panels"}},
		{"a sold holding", []bson.D{ok, found(), found()},
			func(s *Store) error { _, err := s.OwnerHoldings().RemoveHolding(ctx, "BTCUSDT"); return err },
			[]string{"desk.holdings", "desk.holdings_live"}},
		{"a changed holding", ledger(found(), found(), 1),
			func(s *Store) error {
				_, err := s.OwnerHoldings().SetHolding(ctx, *entry("NVDA", 1, 60, "USD"))
				return err
			},
			[]string{"desk.holdings", "desk.holdings_live"}},
		{"the live account", []bson.D{accounts(1), found()},
			func(s *Store) error { _, err := s.GuardAccount(ctx); return err },
			[]string{"desk.paperbot_account"}},
		{"the paper account", []bson.D{found(bson.D{{Key: "_id", Value: "bot"}}), found(), found()},
			func(s *Store) error { _, err := s.PaperAccounts().PaperBot(ctx); return err },
			[]string{"desk.paperbot_account", "desk.paperbot_curve", "desk.paperbot_trades"}},
		{"the paper challenger", []bson.D{found(bson.D{{Key: "_id", Value: "challenger"}}), found(), found()},
			func(s *Store) error { _, err := s.PaperAccounts().PaperChallenger(ctx); return err },
			[]string{"desk.paperbot_account", "desk.paperbot_curve_challenger", "desk.paperbot_trades_challenger"}},
		{"its curve", []bson.D{accounts(1), found()},
			func(s *Store) error { _, err := s.GuardCurve(ctx, nil); return err },
			[]string{"desk.paperbot_account", "desk.paperbot_curve_portfolio"}},
		{"its past", []bson.D{found()},
			func(s *Store) error { _, err := s.GuardPast(ctx); return err },
			[]string{"desk.paperbot_past"}},
		{"dollar rates", []bson.D{found()},
			func(s *Store) error { _, err := s.DollarRates(ctx, nil); return err },
			[]string{"market.rule_inputs"}},
	} {
		runMocked(t, tt.name, tt.replies, func(mt *mtest.T, s *Store) {
			s.market, s.desk = mt.Client.Database("market"), mt.Client.Database("desk")
			if err := tt.call(s); err != nil {
				mt.Fatal(err)
			}
			var got []string
			for _, e := range mt.GetAllStartedEvents() {
				got = append(got, e.Command.Lookup("$db").StringValue()+"."+e.Command.Lookup(e.CommandName).StringValue())
			}
			slices.Sort(got)
			if got = slices.Compact(got); !slices.Equal(got, tt.want) {
				mt.Errorf("used %v, want %v", got, tt.want)
			}
		})
	}
}
