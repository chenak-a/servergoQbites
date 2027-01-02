package fallguard

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/chenak/hackernews/querylimits"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const dayMs = 86_400_000

const (
	guardPanelColl   = "guard_panels"
	guardPastColl    = "paperbot_past"
	paperAccountColl = "paperbot_account"
	// The accounts in paperAccountColl; guardID is also the replay in guardPastColl.
	// The curve of each is in guardCurveColl + its id.
	guardID        = "guard"
	portfolioID    = "portfolio"
	guardCurveColl = "paperbot_curve_"
	// What the rule reads from outside; dollarID is the US dollar in Canadian dollars.
	ruleInputsColl = "rule_inputs"
	dollarID       = "CAD=X"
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

// Store reads market-produced rule data and owner-produced account data.
type Store struct {
	market  *mongo.Database
	desk    *mongo.Database
	symbols Symbols
}

func NewStore(market, desk *mongo.Database, symbols Symbols) *Store {
	return &Store{market: market, desk: desk, symbols: symbols}
}

// FallGuard returns the trading rule replayed on one asset, or nil when the
// pipeline has not computed it yet.
func (s *Store) FallGuard(ctx context.Context, name string) (*GuardPanel, error) {
	if err := s.symbols.ValidateSymbol(ctx, name); err != nil {
		return nil, err
	}
	return findByID[GuardPanel](ctx, s.market.Collection(guardPanelColl), name)
}

// GuardStances returns where the rule stands on every asset of ListSymbols it has
// been computed for, sorted by symbol.
func (s *Store) GuardStances(ctx context.Context) ([]*GuardStance, error) {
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
func (s *Store) liveAccount(ctx context.Context) (string, error) {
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
func (s *Store) GuardAccount(ctx context.Context) (*GuardAccount, error) {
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
func (s *Store) GuardPast(ctx context.Context) (*GuardPast, error) {
	return findByID[GuardPast](ctx, s.desk.Collection(guardPastColl), guardID)
}

// GuardCurve returns the points of the live account from since on, oldest first.
func (s *Store) GuardCurve(ctx context.Context, since *float64) ([]*GuardPoint, error) {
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

// DollarRates returns the US dollar's daily rate from since on, or nil until the
// pipeline has stored one. A day without trading has no entry, so it begins with
// the last day before since.
func (s *Store) DollarRates(ctx context.Context, since *float64) (*DollarRates, error) {
	stored, err := findByID[DollarRates](ctx, s.market.Collection(ruleInputsColl), dollarID)
	if err != nil || stored == nil {
		return nil, err
	}
	rates, now := &DollarRates{}, float64(time.Now().UnixMilli())
	for i := range min(len(stored.T), len(stored.Cad)) {
		day, cad := stored.T[i], stored.Cad[i]
		// The day that is still running is stored too.
		over := day+dayMs <= now
		if !over || !(cad > 0) || math.IsInf(cad, 1) {
			continue
		}
		if since != nil && day < *since { // Only the last of these days stays.
			rates.T, rates.Cad = rates.T[:0], rates.Cad[:0]
		}
		rates.T, rates.Cad = append(rates.T, day), append(rates.Cad, cad)
	}
	if len(rates.T) == 0 {
		return nil, nil
	}
	return rates, nil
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
