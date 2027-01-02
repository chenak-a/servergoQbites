package database

import (
	"context"
	"errors"
	"time"

	"github.com/chenak/hackernews/graph/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	// orderBookColl holds one document per crypto pair, replaced about once a
	// second by the engine's order book collector.
	orderBookColl  = "orderbook_live"
	orderBookLive  = "live"
	orderBookFresh = 5 * time.Second
)

// OrderBook returns the live order book and trades of an asset, or nil when
// there is none: equities have no book, and a pair has none until the
// collector has run for it. A book the collector stopped updating is still
// returned, marked stale.
func (s *MarketStore) OrderBook(ctx context.Context, name string) (*model.OrderBook, error) {
	if !isCrypto(name) {
		return nil, nil
	}
	var book model.OrderBook
	err := s.marketCollection(orderBookColl).FindOne(ctx, bson.M{"_id": name}).Decode(&book)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	book = withAge(book, time.Now()).WithNonNilLists()
	return &book, nil
}

// withAge judges how current a book is at now. The collector stamps receivedAt
// with its own clock, not the exchange's, so only that clock has to agree with ours.
func withAge(book model.OrderBook, now time.Time) model.OrderBook {
	book.AgeMs = max(0, float64(now.UnixMilli())-book.ReceivedAt)
	book.Stale = book.Status != orderBookLive || book.AgeMs > float64(orderBookFresh.Milliseconds())
	return book
}
