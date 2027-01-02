package database

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func paperDocs(updated time.Time) []bson.D {
	return []bson.D{
		found(bson.D{{Key: "_id", Value: "bot"}, {Key: "updatedAt", Value: updated.UnixMilli()}, {Key: "equity", Value: 10_100.0}, {Key: "rivalStart", Value: 9_900.0}, {Key: "slots", Value: bson.A{
			bson.D{{Key: "symbol", Value: "NVDA"}, {Key: "entry", Value: bson.D{{Key: "t", Value: int64(5)}, {Key: "price", Value: 140.5}}},
				{Key: "levels", Value: bson.A{bson.D{{Key: "source", Value: "market"}, {Key: "buyAt", Value: nil}, {Key: "sellAt", Value: 604.0}}}}},
			bson.D{{Key: "symbol", Value: "BTCUSDT"}, {Key: "entry", Value: nil}},
		}}}),
		found(bson.D{{Key: "symbol", Value: "NVDA"}, {Key: "side", Value: "sell"}, {Key: "gain", Value: 0.25}}, bson.D{{Key: "symbol", Value: "NVDA"}, {Key: "side", Value: "buy"}, {Key: "gain", Value: nil}}),
		found(bson.D{{Key: "_id", Value: int64(2)}, {Key: "equity", Value: 2.0}}, bson.D{{Key: "_id", Value: int64(1)}, {Key: "equity", Value: 1.0}}),
	}
}

func TestPaperBot(t *testing.T) {
	runMocked(t, "running", paperDocs(time.Now()), func(mt *mtest.T, s *Store) {
		bot, err := s.PaperAccounts().PaperBot(context.Background())
		if err != nil || bot == nil {
			mt.Fatalf("bot = %+v, err = %v", bot, err)
		}
		nvda, btc := bot.Slots[0], bot.Slots[1]
		if bot.Stale || bot.Equity != 10_100 || nvda.Entry.Price != 140.5 || nvda.Levels[0].BuyAt != nil || *nvda.Levels[0].SellAt != 604 {
			mt.Errorf("account not mapped: %+v, %+v", bot, nvda)
		}
		if btc.Entry != nil || btc.Levels == nil || btc.Replay == nil {
			mt.Errorf("an asset in cash not mapped: %+v", btc)
		}
		if len(bot.Trades) != 2 || *bot.Trades[0].Gain != 0.25 || bot.Trades[1].Gain != nil {
			mt.Errorf("trades not mapped: %+v", bot.Trades)
		}
		if bot.Curve[0].Day != 1 || bot.Curve[1].Equity != 2 {
			mt.Error("the curve must run forward in time")
		}
	})
	runMocked(t, "stopped", paperDocs(time.Now().Add(-6*time.Minute)), func(mt *mtest.T, s *Store) {
		if bot, err := s.PaperBot(context.Background()); err != nil || !bot.Stale {
			mt.Errorf("a stopped bot looks live: %+v, %v", bot, err)
		}
	})
	runMocked(t, "challenger", paperDocs(time.Now()), func(mt *mtest.T, s *Store) {
		bot, err := s.PaperAccounts().PaperChallenger(context.Background())
		if err != nil || bot == nil || bot.RivalStart == nil || *bot.RivalStart != 9_900 {
			mt.Fatalf("bot = %+v, err = %v", bot, err)
		}
		account := mt.GetStartedEvent().Command
		if id := account.Lookup("filter", "_id").StringValue(); id != "challenger" {
			mt.Errorf("read account %q", id)
		}
		for _, want := range []string{"paperbot_trades_challenger", "paperbot_curve_challenger"} {
			if got := mt.GetStartedEvent().Command.Lookup("find").StringValue(); got != want {
				mt.Errorf("read %s, want %s", got, want)
			}
		}
	})
	runMocked(t, "challenger never ran", []bson.D{found()}, func(mt *mtest.T, s *Store) {
		if bot, err := s.PaperChallenger(context.Background()); bot != nil || err != nil {
			mt.Errorf("bot = %+v, err = %v; want neither", bot, err)
		}
	})
	runMocked(t, "never ran", []bson.D{found()}, func(mt *mtest.T, s *Store) {
		if bot, err := s.PaperBot(context.Background()); bot != nil || err != nil {
			mt.Errorf("bot = %+v, err = %v; want neither", bot, err)
		}
	})
}
