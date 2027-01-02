package database

import (
	"context"
	"errors"

	"github.com/chenak/hackernews/graph/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// tradeBookColl holds one document per stock, replaced every few minutes while
// the market is open by the engine's trade book collector.
const tradeBookColl = "tradebook_live"

// TradeBook returns the shares of a stock traded at each price, or nil when
// there is none: crypto pairs have an order book instead, and a stock has none
// until the collector has run for it.
func (s *MarketStore) TradeBook(ctx context.Context, name string) (*model.TradeBook, error) {
	if isCrypto(name) {
		return nil, nil
	}
	var book model.TradeBook
	err := s.marketCollection(tradeBookColl).FindOne(ctx, bson.M{"_id": name}).Decode(&book)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	book = book.WithNonNilLists()
	return &book, nil
}
