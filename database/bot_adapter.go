package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/chenak/hackernews/bot"
	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/market"
	"go.mongodb.org/mongo-driver/mongo"
)

// BotStore adapts the bot capability to the historical GraphQL model.
type BotStore struct {
	store *bot.Store
}

// BotDomain returns the GraphQL-independent precomputed bot capability.
func (s *Store) BotDomain() *bot.Store {
	return bot.NewStoreWithRegistry(s.market, s.Assets())
}

// BotData returns the GraphQL-shaped bot reader.
func (s *Store) BotData() *BotStore {
	return &BotStore{store: s.BotDomain()}
}

func (s *BotStore) Bot(ctx context.Context, name string) (*model.Bot, error) {
	result, err := s.store.Bot(ctx, name)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, fmt.Errorf("asset %q: %w", name, market.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	return marketBot(result), nil
}
