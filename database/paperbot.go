package database

import (
	"context"

	"github.com/chenak/hackernews/paper"
)

// Guard also reads accounts from this shared owner collection.
const paperAccountColl = "paperbot_account"

// MaxPaperRows caps the trades and days of the paper-account curve.
const MaxPaperRows = paper.MaxPaperRows

// PaperAccounts returns the practice-account capability for the owner database.
func (s *Store) PaperAccounts() *paper.Store {
	return paper.NewStore(s.desk)
}

// PaperBot retains the original Store API.
func (s *Store) PaperBot(ctx context.Context) (*paper.PaperBot, error) {
	return s.PaperAccounts().PaperBot(ctx)
}

// PaperChallenger retains the original Store API.
func (s *Store) PaperChallenger(ctx context.Context) (*paper.PaperBot, error) {
	return s.PaperAccounts().PaperChallenger(ctx)
}
