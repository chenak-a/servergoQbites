// Package exchangerates reads the pipeline's historical currency rates.
package exchangerates

import (
	"context"
	"errors"
	"math"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	ruleInputsColl = "rule_inputs"
	dollarID       = "CAD=X"
	dayMs          = 86_400_000
)

type DollarRates struct {
	T   []float64 `json:"t" bson:"day"`
	Cad []float64 `json:"cad" bson:"close"`
}

// Store reads rates from the market database.
type Store struct {
	market *mongo.Database
}

func NewStore(market *mongo.Database) *Store {
	return &Store{market: market}
}

// DollarRates returns completed, usable daily USD/CAD rates, starting with the
// last available rate before since. It returns nil when no usable rate exists.
func (s *Store) DollarRates(ctx context.Context, since *float64) (*DollarRates, error) {
	var stored DollarRates
	err := s.market.Collection(ruleInputsColl).FindOne(ctx, bson.M{"_id": dollarID}).Decode(&stored)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rates, now := &DollarRates{}, float64(time.Now().UnixMilli())
	for i := range min(len(stored.T), len(stored.Cad)) {
		day, cad := stored.T[i], stored.Cad[i]
		over := day+dayMs <= now
		if !over || !(cad > 0) || math.IsInf(cad, 1) {
			continue
		}
		if since != nil && day < *since {
			rates.T, rates.Cad = rates.T[:0], rates.Cad[:0]
		}
		rates.T, rates.Cad = append(rates.T, day), append(rates.Cad, cad)
	}
	if len(rates.T) == 0 {
		return nil, nil
	}
	return rates, nil
}
