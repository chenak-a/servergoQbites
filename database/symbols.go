package database

import (
	"github.com/chenak/hackernews/assetregistry"
	"github.com/chenak/hackernews/symbolregistry"
)

// Assets returns the market-only asset metadata and routing capability.
func (s *Store) Assets() *assetregistry.Store {
	return assetregistry.NewStore(s.market)
}

// Symbols returns the independent market-registry and owner-filter capability.
func (s *Store) Symbols() *symbolregistry.Store {
	return symbolregistry.NewStoreWithHeldSymbolState(s.market, s.HoldingsDomain().HeldSymbolState)
}
