// Package marketbook owns live order-book and equity trade-book reads.
package marketbook

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	orderBookColl  = "orderbook_live"
	tradeBookColl  = "tradebook_live"
	orderBookLive  = "live"
	orderBookFresh = 5 * time.Second
)

// Store reads live books from the market database.
type Store struct {
	market *mongo.Database
}

// NewStore uses the market database for all live-book reads.
func NewStore(market *mongo.Database) *Store {
	return &Store{market: market}
}

// OrderBook returns the live order book of a crypto pair, or nil when there is
// no book. A book the collector stopped updating is returned marked stale.
func (s *Store) OrderBook(ctx context.Context, name string) (*OrderBook, error) {
	if !IsCrypto(name) {
		return nil, nil
	}
	var book OrderBook
	err := s.market.Collection(orderBookColl).FindOne(ctx, bson.M{"_id": name}).Decode(&book)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	book = withAge(book, time.Now()).WithNonNilLists()
	return &book, nil
}

// TradeBook returns the shares traded at each price for an equity, or nil when
// there is no book. Crypto pairs have an order book instead.
func (s *Store) TradeBook(ctx context.Context, name string) (*TradeBook, error) {
	if IsCrypto(name) {
		return nil, nil
	}
	var book TradeBook
	err := s.market.Collection(tradeBookColl).FindOne(ctx, bson.M{"_id": name}).Decode(&book)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	book = book.WithNonNilLists()
	return &book, nil
}

// IsCrypto reports whether a symbol is a crypto pair quoted in USDT.
func IsCrypto(name string) bool {
	const quote = "USDT"
	return len(name) > len(quote) && name[len(name)-len(quote):] == quote
}

func withAge(book OrderBook, now time.Time) OrderBook {
	book.AgeMs = max(0, float64(now.UnixMilli())-book.ReceivedAt)
	book.Stale = book.Status != orderBookLive || book.AgeMs > float64(orderBookFresh.Milliseconds())
	return book
}
