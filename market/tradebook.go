package market

import "context"

// TradeBook returns the shares of a stock traded at each price, or nil when
// there is none: crypto pairs have an order book instead, and a stock has none
// until the collector has run for it. marketbook owns the live-book read.
func (s *Store) TradeBook(ctx context.Context, name string) (*TradeBook, error) {
	return s.books.TradeBook(ctx, name)
}
