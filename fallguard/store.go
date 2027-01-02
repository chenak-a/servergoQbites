package fallguard

import (
	"context"
	"errors"
	"time"

	"github.com/chenak/hackernews/exchangerates"
	"github.com/chenak/hackernews/querylimits"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	guardPanelColl   = "guard_panels"
	guardPastColl    = "paperbot_past"
	paperAccountColl = "paperbot_account"
	// The accounts in paperAccountColl; guardID is also the replay in guardPastColl.
	// The curve of each is in guardCurveColl + its id.
	guardID        = "guard"
	portfolioID    = "portfolio"
	guardCurveColl = "paperbot_curve_"
	// The bot updates every few seconds.
	guardFresh = 2 * time.Minute
	// MaxGuardPoints caps the points of the live curve that are served.
	MaxGuardPoints = querylimits.MaxGuardPoints
)

// Symbols supplies the market registry and its existing held-symbol filtering.
type Symbols interface {
	ValidateSymbol(context.Context, string) error
	ListSymbols(context.Context) ([]string, []string, error)
}

// RuleStore reads market-produced rule data and owner-produced account data.
type RuleStore struct {
	market  *mongo.Database
	desk    *mongo.Database
	symbols Symbols
}

// NewRuleStore constructs the rule capability without a currency-rate method.
func NewRuleStore(market, desk *mongo.Database, symbols Symbols) *RuleStore {
	return &RuleStore{market: market, desk: desk, symbols: symbols}
}

// Store preserves the combined Fall Guard and currency-rate API.
type Store struct {
	market  *mongo.Database
	desk    *mongo.Database
	symbols Symbols
}

func NewStore(market, desk *mongo.Database, symbols Symbols) *Store {
	return &Store{market: market, desk: desk, symbols: symbols}
}

func (s *Store) rules() *RuleStore {
	return NewRuleStore(s.market, s.desk, s.symbols)
}

// FallGuard delegates to the rule-only capability.
func (s *Store) FallGuard(ctx context.Context, name string) (*GuardPanel, error) {
	return s.rules().FallGuard(ctx, name)
}

// GuardStances delegates to the rule-only capability.
func (s *Store) GuardStances(ctx context.Context) ([]*GuardStance, error) {
	return s.rules().GuardStances(ctx)
}

// GuardAccount delegates to the rule-only capability.
func (s *Store) GuardAccount(ctx context.Context) (*GuardAccount, error) {
	return s.rules().GuardAccount(ctx)
}

// GuardPast delegates to the rule-only capability.
func (s *Store) GuardPast(ctx context.Context) (*GuardPast, error) {
	return s.rules().GuardPast(ctx)
}

// GuardCurve delegates to the rule-only capability.
func (s *Store) GuardCurve(ctx context.Context, since *float64) ([]*GuardPoint, error) {
	return s.rules().GuardCurve(ctx, since)
}

// FallGuard returns the trading rule replayed on one asset, or nil when the
// pipeline has not computed it yet.
func (s *RuleStore) FallGuard(ctx context.Context, name string) (*GuardPanel, error) {
	if err := s.symbols.ValidateSymbol(ctx, name); err != nil {
		return nil, err
	}
	return findByID[GuardPanel](ctx, s.market.Collection(guardPanelColl), name)
}

// GuardStances returns where the rule stands on every asset of ListSymbols it has
// been computed for, sorted by symbol.
func (s *RuleStore) GuardStances(ctx context.Context) ([]*GuardStance, error) {
	crypto, stocks, err := s.symbols.ListSymbols(ctx)
	if err != nil {
		return nil, err
	}
	at := func(field string, index int) bson.M { return bson.M{"$arrayElemAt": bson.A{"$" + field, index}} }
	fields := bson.M{
		"since": 1, "reason": 1, "keepUntil": 1, "inBadYear": 1, "start": 1, "drop": 1, "holdDrop": 1,
		"from": at("t", 0), "part": at("part", -1), "equity": at("equity", -1), "hold": at("hold", -1),
	}
	stances := []*GuardStance{}
	shown := bson.M{"_id": bson.M{"$in": append(crypto, stocks...)}}
	err = all(ctx, s.market.Collection(guardPanelColl), shown, &stances, options.Find().SetSort(bson.M{"_id": 1}).SetProjection(fields))
	return stances, err
}

// liveAccount names the account to show: the owner's holdings, or the practice
// money while the bot has taken none over.
func (s *RuleStore) liveAccount(ctx context.Context) (string, error) {
	n, err := s.desk.Collection(paperAccountColl).CountDocuments(ctx, bson.M{"_id": portfolioID})
	if err != nil {
		return "", err
	}
	if n > 0 {
		return portfolioID, nil
	}
	return guardID, nil
}

// GuardAccount returns the rule's live practice account, or nil when the bot has never run.
func (s *RuleStore) GuardAccount(ctx context.Context) (*GuardAccount, error) {
	id, err := s.liveAccount(ctx)
	if err != nil {
		return nil, err
	}
	account, err := findByID[GuardAccount](ctx, s.desk.Collection(paperAccountColl), id)
	if account != nil {
		account.Own = id == portfolioID
		account.Stale = float64(time.Now().UnixMilli())-account.UpdatedAt > float64(guardFresh.Milliseconds())
	}
	return account, err
}

// GuardPast returns the practice money replayed over history, or nil when the bot has never run.
func (s *RuleStore) GuardPast(ctx context.Context) (*GuardPast, error) {
	return findByID[GuardPast](ctx, s.desk.Collection(guardPastColl), guardID)
}

// GuardCurve returns the points of the live account from since on, oldest first.
func (s *RuleStore) GuardCurve(ctx context.Context, since *float64) ([]*GuardPoint, error) {
	id, err := s.liveAccount(ctx)
	if err != nil {
		return nil, err
	}
	filter := bson.M{}
	if since != nil {
		filter["_id"] = bson.M{"$gte": *since}
	}
	points := []*GuardPoint{}
	err = all(ctx, s.desk.Collection(guardCurveColl+id), filter, &points, options.Find().SetSort(bson.M{"_id": 1}).SetLimit(MaxGuardPoints))
	return points, err
}

// DollarRates preserves the original Fall Guard entry point for currency rates.
func (s *Store) DollarRates(ctx context.Context, since *float64) (*DollarRates, error) {
	return exchangerates.NewStore(s.market).DollarRates(ctx, since)
}

// findByID decodes one document, or returns nil when it does not exist.
func findByID[T any](ctx context.Context, collection *mongo.Collection, id string) (*T, error) {
	var doc T
	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func all(ctx context.Context, collection *mongo.Collection, filter bson.M, out any, opts ...*options.FindOptions) error {
	cursor, err := collection.Find(ctx, filter, opts...)
	if err != nil {
		return err
	}
	return cursor.All(ctx, out)
}
