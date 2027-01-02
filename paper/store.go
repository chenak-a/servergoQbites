// Package paper owns practice-account models and MongoDB reads.
package paper

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/chenak/hackernews/querylimits"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	paperAccountColl = "paperbot_account"
	paperTradesColl  = "paperbot_trades"
	paperCurveColl   = "paperbot_curve"
	// The challenger's account is in the same collection; its trades and curve are not.
	challengerTradesColl = "paperbot_trades_challenger"
	challengerCurveColl  = "paperbot_curve_challenger"
	// The bot updates once a minute.
	paperFresh = 5 * time.Minute
	// MaxPaperRows caps the trades and the days of the curve that are served.
	MaxPaperRows = querylimits.MaxPaperRows
)

// Store reads practice accounts from the configured owner database only.
type Store struct {
	desk *mongo.Database
}

// NewStore uses the provided owner database for all paper-account reads.
func NewStore(desk *mongo.Database) *Store {
	return &Store{desk: desk}
}

// PaperBot returns the paper account with its latest trades, or nil when the
// bot has never run.
func (s *Store) PaperBot(ctx context.Context) (*PaperBot, error) {
	return s.paperAccount(ctx, "bot", paperTradesColl, paperCurveColl)
}

// PaperChallenger returns the account of the model on trial beside PaperBot, or
// nil when it has never run.
func (s *Store) PaperChallenger(ctx context.Context) (*PaperBot, error) {
	return s.paperAccount(ctx, "challenger", challengerTradesColl, challengerCurveColl)
}

func (s *Store) paperAccount(ctx context.Context, id, trades, curve string) (*PaperBot, error) {
	var bot PaperBot
	err := s.desk.Collection(paperAccountColl).FindOne(ctx, bson.M{"_id": id}).Decode(&bot)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := s.latest(ctx, trades, "t", &bot.Trades); err != nil {
		return nil, err
	}
	if err := s.latest(ctx, curve, "_id", &bot.Curve); err != nil {
		return nil, err
	}
	slices.Reverse(bot.Curve)
	bot.Stale = float64(time.Now().UnixMilli())-bot.UpdatedAt > float64(paperFresh.Milliseconds())
	bot = bot.WithNonNilLists()
	return &bot, nil
}

// latest decodes the newest MaxPaperRows documents by field into out, newest first.
func (s *Store) latest(ctx context.Context, collection, field string, out any) error {
	opts := options.Find().SetSort(bson.M{field: -1}).SetLimit(MaxPaperRows)
	cursor, err := s.desk.Collection(collection).Find(ctx, bson.M{}, opts)
	if err != nil {
		return err
	}
	return cursor.All(ctx, out)
}
