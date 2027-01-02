package market

import "context"

// OrderBook preserves the market package API for live-book reads.
func (s *Store) OrderBook(ctx context.Context, name string) (*OrderBook, error) {
	return s.books.OrderBook(ctx, name)
}
