package database

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestTradeBook(t *testing.T) {
	doc := found(bson.D{
		{Key: "_id", Value: "AAPL"}, {Key: "t", Value: int64(1_800_000_000_000)}, {Key: "last", Value: 342.5},
		{Key: "ranges", Value: bson.A{bson.D{{Key: "days", Value: 5}, {Key: "groups", Value: bson.A{
			bson.D{{Key: "bucketSize", Value: 0.5}, {Key: "mostTraded", Value: 341.5}, {Key: "rows", Value: bson.A{
				bson.D{{Key: "price", Value: 342.5}, {Key: "shares", Value: 1200}}}}},
			bson.D{{Key: "bucketSize", Value: 1}},
		}}}}},
	})
	runMocked(t, "stock", []bson.D{doc}, func(mt *mtest.T, s *Store) {
		book, err := s.TradeBook(context.Background(), "AAPL")
		if err != nil || book == nil {
			mt.Fatalf("book = %+v, err = %v", book, err)
		}
		groups := book.Ranges[0].Groups
		if book.Name != "AAPL" || book.T != 1_800_000_000_000 || book.Ranges[0].Days != 5 || groups[0].MostTraded != 341.5 || groups[0].Rows[0].Shares != 1200 {
			mt.Errorf("not mapped: %+v, %+v", book, groups[0])
		}
		if book.Minutes == nil || groups[1].Rows == nil {
			mt.Error("a list missing from the document must be empty, not null")
		}
		if cmd := lastFind(mt); cmd.Lookup("find").StringValue() != "tradebook_live" || cmd.Lookup("filter", "_id").StringValue() != "AAPL" {
			mt.Errorf("sent %v", cmd)
		}
	})
	runMocked(t, "collector never ran", []bson.D{found()}, func(mt *mtest.T, s *Store) {
		if book, err := s.TradeBook(context.Background(), "AAPL"); book != nil || err != nil {
			mt.Errorf("book = %+v, err = %v; want neither", book, err)
		}
	})
	runMocked(t, "crypto", nil, func(mt *mtest.T, s *Store) {
		if book, err := s.TradeBook(context.Background(), "BTCUSDT"); book != nil || err != nil {
			mt.Errorf("book = %+v, err = %v; want neither, without asking the database", book, err)
		}
	})
}
