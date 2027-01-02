package database

import (
	"context"

	"github.com/chenak/hackernews/exchangerates"
	"github.com/chenak/hackernews/graph/model"
)

// ExchangeRates exposes the independent market-database rate capability.
func (s *Store) ExchangeRates() *exchangerates.Store { return exchangerates.NewStore(s.market) }

// DollarRates preserves the original Store entry point.
func (s *Store) DollarRates(ctx context.Context, since *float64) (*model.DollarRates, error) {
	return s.ExchangeRates().DollarRates(ctx, since)
}
