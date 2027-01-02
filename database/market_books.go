package database

import "github.com/chenak/hackernews/marketbook"

// MarketBooks returns the market-only live-book capability.
func (s *Store) MarketBooks() *marketbook.Store {
	return marketbook.NewStore(s.market)
}
