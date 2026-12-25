package database

import (
	"context"
	"testing"
	"time"

	"github.com/chenak/hackernews/graph/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func bookDoc(status string, receivedAt time.Time) bson.D {
	return found(bson.D{
		{Key: "_id", Value: "BTCUSDT"},
		{Key: "source", Value: "coinbase"},
		{Key: "status", Value: status},
		{Key: "receivedAt", Value: receivedAt.UnixMilli()},
		{Key: "t", Value: int64(1_800_000_000_000)},
		{Key: "bestBid", Value: 100.5},
		{Key: "bids", Value: bson.A{bson.D{{Key: "price", Value: 100.0}, {Key: "size", Value: 2.0}, {Key: "total", Value: 2.0}}}},
		{Key: "groups", Value: bson.A{bson.D{{Key: "bucketSize", Value: 50.0}, {Key: "bids", Value: bson.A{bson.D{{Key: "price", Value: 50.0}, {Key: "total", Value: 7.0}}}}}}},
		{Key: "walls", Value: bson.A{bson.D{{Key: "side", Value: "bid"}, {Key: "since", Value: int64(1_799_999_940_000)}}}},
		{Key: "trades", Value: bson.A{bson.D{{Key: "id", Value: int64(1_199_389_786)}, {Key: "side", Value: "buy"}, {Key: "fills", Value: 3}, {Key: "large", Value: true}}}},
		{Key: "flow", Value: bson.D{{Key: "seconds", Value: 60.0}, {Key: "buy", Value: 1.5}}},
	})
}

func TestOrderBookDecodesTheLiveDocument(t *testing.T) {
	runMocked(t, "live", []bson.D{bookDoc("live", time.Now())}, func(mt *mtest.T, s *Store) {
		book, err := s.OrderBook(context.Background(), "BTCUSDT")
		if err != nil || book == nil {
			mt.Fatalf("book = %+v, err = %v", book, err)
		}
		if book.Stale || book.Name != "BTCUSDT" || book.T != 1_800_000_000_000 || book.BestBid != 100.5 {
			mt.Errorf("header not mapped: %+v", book)
		}
		if len(book.Bids) != 1 || book.Bids[0].Total != 2 || book.Walls[0].Since != 1_799_999_940_000 || book.Flow.Buy != 1.5 {
			mt.Errorf("parts not mapped: %+v", book)
		}
		if g := book.Groups[0]; g.BucketSize != 50 || g.Bids[0].Total != 7 || g.Asks == nil {
			mt.Errorf("grouping not mapped: %+v", g)
		}
		if p := book.Trades[0]; p.ID != 1_199_389_786 || p.Fills != 3 || !p.Large {
			mt.Errorf("trade not mapped: %+v", p)
		}
		if book.Asks == nil || book.Depth == nil || book.WallEvents == nil || book.LargeTrades == nil {
			mt.Error("a list missing from the document must be empty, not null")
		}
		if cmd := lastFind(mt); cmd.Lookup("find").StringValue() != orderBookColl || cmd.Lookup("filter", "_id").StringValue() != "BTCUSDT" {
			mt.Errorf("sent %v", cmd)
		}
	})
}

func TestOrderBookIsNullWhenThereIsNone(t *testing.T) {
	runMocked(t, "collector never ran", []bson.D{found()}, func(mt *mtest.T, s *Store) {
		if book, err := s.OrderBook(context.Background(), "BTCUSDT"); book != nil || err != nil {
			mt.Errorf("book = %+v, err = %v; want neither", book, err)
		}
	})
	runMocked(t, "equity", nil, func(mt *mtest.T, s *Store) {
		if book, err := s.OrderBook(context.Background(), "AAPL"); book != nil || err != nil {
			mt.Errorf("book = %+v, err = %v; want neither, without asking the database", book, err)
		}
	})
}

func TestOrderBookDatabaseErrorIsReported(t *testing.T) {
	failure := mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Name: "Unauthorized", Message: "denied"})
	runMocked(t, "unauthorized", []bson.D{failure}, func(mt *mtest.T, s *Store) {
		if _, err := s.OrderBook(context.Background(), "BTCUSDT"); err == nil {
			mt.Error("a failed read looked like a missing book")
		}
	})
}

func TestOrderBookStaleness(t *testing.T) {
	now := time.UnixMilli(1_800_000_000_000)
	for _, tt := range []struct {
		name   string
		status string
		age    time.Duration
		stale  bool
		ageMs  float64
	}{
		{"just written", "live", time.Second, false, 1000},
		{"at the limit", "live", orderBookFresh, false, 5000},
		{"collector died", "live", orderBookFresh + time.Millisecond, true, 5001},
		{"feed lost", "reconnecting", 0, true, 0},
		{"collector stopped", "stopped", time.Second, true, 1000},
		{"stamped slightly ahead of us", "live", -time.Second, false, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := withAge(model.OrderBook{Status: tt.status, ReceivedAt: float64(now.Add(-tt.age).UnixMilli())}, now)
			if got.Stale != tt.stale || got.AgeMs != tt.ageMs {
				t.Errorf("stale = %t, age = %v ms; want %t, %v", got.Stale, got.AgeMs, tt.stale, tt.ageMs)
			}
		})
	}
}
