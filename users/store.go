// Package users owns legacy user-balance models and reads.
package users

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// ErrNotFound identifies a missing user.
var ErrNotFound = errors.New("not found")

// User is a user's last synced balances.
type User struct {
	Name     string
	Balances map[string]float64
}

// Store reads user balances from the market database.
type Store struct {
	market *mongo.Database
}

func NewStore(market *mongo.Database) *Store { return &Store{market: market} }

// User returns a user's crypto balances.
func (s *Store) User(ctx context.Context, name string) (*User, error) {
	var doc struct {
		UserName string             `bson:"UserName"`
		Balance  map[string]float64 `bson:"balance"`
	}
	err := s.market.Collection("usercrypto").FindOne(ctx, bson.M{"UserName": name}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, fmt.Errorf("user %q: %w", name, ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	return &User{Name: doc.UserName, Balances: doc.Balance}, nil
}
