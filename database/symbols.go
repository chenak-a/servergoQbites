package database

import "github.com/chenak/hackernews/symbolregistry"

// Symbols returns the independent market-registry and owner-filter capability.
func (s *Store) Symbols() *symbolregistry.Store {
	return symbolregistry.NewStoreWithHeldSymbolState(s.market, s.HoldingsDomain().HeldSymbolState)
}
