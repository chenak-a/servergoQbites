// Package assetregistry reads asset routing and metadata from the market registry.
package assetregistry

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// Asset is the registry's routing and metadata document for a market asset.
type Asset struct {
	Name       string    `bson:"name"`
	Projection float64   `bson:"projection"`
	TimeFrame  TimeFrame `bson:"TimeFrame"`
	GainLose   GainLose  `bson:"gainlose"`
}

// TimeFrame routes an asset to its candle and bot collections.
type TimeFrame struct {
	Label      string `bson:"heur"`
	CandleColl string `bson:"dataid"`
	BotColl    string `bson:"botid"`
}

// GainLose contains trailing returns for the asset.
type GainLose struct {
	Day   float64 `bson:"24h"`
	Week  float64 `bson:"1w"`
	Month float64 `bson:"1M"`
}

// Store reads asset metadata without an owner-filtered symbol listing.
type Store struct {
	market *mongo.Database
}

func NewStore(market *mongo.Database) *Store {
	return &Store{market: market}
}

// Asset looks up one registry document. A missing asset returns
// mongo.ErrNoDocuments.
func (s *Store) Asset(ctx context.Context, name string) (Asset, error) {
	var asset Asset
	err := s.market.Collection("datastore").FindOne(ctx, bson.M{"name": name}).Decode(&asset)
	return asset, err
}
