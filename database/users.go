package database

import (
	"context"

	"github.com/chenak/hackernews/graph/model"
	"github.com/chenak/hackernews/users"
)

// UserDomain returns the GraphQL-independent legacy user capability.
func (s *Store) UserDomain() *users.Store { return users.NewStore(s.market) }

// UserData returns the GraphQL-compatible user capability.
func (s *Store) UserData() *UserStore { return &UserStore{store: s.UserDomain()} }

type UserStore struct{ store *users.Store }

func (s *UserStore) User(ctx context.Context, name string) (*model.User, error) {
	return adaptUser(ctx, s.store, name)
}

func adaptUser(ctx context.Context, store interface {
	User(context.Context, string) (*users.User, error)
}, name string) (*model.User, error) {
	user, err := store.User(ctx, name)
	if err != nil {
		return nil, err
	}
	balances := make([]*model.Balance, 0, len(user.Balances))
	for symbol, total := range user.Balances {
		balances = append(balances, &model.Balance{CryptoName: symbol, Totale: total})
	}
	return &model.User{Nameuser: user.Name, Balance: balances}, nil
}
