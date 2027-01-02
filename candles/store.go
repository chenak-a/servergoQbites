package candles

import (
	"context"
	"errors"
	"github.com/chenak/hackernews/querylimits"
	"github.com/chenak/hackernews/symbolregistry"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	openTimeField = "Open time"
)

const (
	// DefaultCandleLimit is the page size when a caller asks for no bars or fewer.
	DefaultCandleLimit = querylimits.DefaultCandles
	// MaxCandleLimit caps how many candles one query field loads.
	MaxCandleLimit = querylimits.MaxCandles
)

// EffectiveCandleLimit returns how many candles a requested limit really loads.
// The complexity budget prices queries with it, so both must share this rule.
func EffectiveCandleLimit(limit int) int {
	return querylimits.Candles(limit)
}

// Registry supplies the routing and metadata for an asset.
type Registry interface {
	Asset(context.Context, string) (symbolregistry.Asset, error)
}

// Store reads market candles and metadata without other market capabilities.
type Store struct {
	market  *mongo.Database
	symbols Registry
}

// NewStore constructs a candle reader using the supplied asset registry.
// Registry lookup errors, including mongo.ErrNoDocuments, are returned unchanged.
func NewStore(marketDB *mongo.Database, registry Registry) *Store {
	return &Store{market: marketDB, symbols: registry}
}

func (s *Store) marketCollection(name string) *mongo.Collection {
	return s.market.Collection(name)
}

// loadDatastore fetches the asset-registry document for an asset.
func (s *Store) loadDatastore(ctx context.Context, name string) (symbolregistry.Asset, error) {
	return s.symbols.Asset(ctx, name)
}

func metadataOf(ds symbolregistry.Asset) Metadata {
	return Metadata{
		Name:       ds.Name,
		Timeframe:  ds.TimeFrame.Label,
		Projection: ds.Projection,
		Returns:    Returns{Day: ds.GainLose.Day, Week: ds.GainLose.Week, Month: ds.GainLose.Month},
	}
}

func decodeCandles(ctx context.Context, cursor *mongo.Cursor) ([]Candle, error) {
	defer cursor.Close(ctx)
	var out []Candle
	for cursor.Next(ctx) {
		var c candleDoc
		if err := cursor.Decode(&c); err != nil {
			return nil, err
		}
		out = append(out, c.toModel())
	}
	return out, cursor.Err()
}

// Data returns an asset's header metadata together with its most recent
// `MaxCandleLimit` candles (ascending).
func (s *Store) Data(ctx context.Context, name string) (*Asset, error) {
	ds, err := s.loadDatastore(ctx, name)
	if err != nil {
		return nil, err
	}
	page, err := s.Candles(ctx, name, nil, MaxCandleLimit)
	if err != nil {
		return nil, err
	}
	return &Asset{Metadata: metadataOf(ds), Candles: page.Candles}, nil
}

// CryptoMeta returns just the per-asset header metadata (name, timeframe,
// projection, gain/loss) without loading any candles.
func (s *Store) CryptoMeta(ctx context.Context, name string) (*Metadata, error) {
	ds, err := s.loadDatastore(ctx, name)
	if err != nil {
		return nil, err
	}
	metadata := metadataOf(ds)
	return &metadata, nil
}

// Candles returns a page of candles for lazy / infinite-scroll loading. With
// `before == nil` it returns the most recent `limit` bars; pass the oldest
// loaded opentime as `before` to backfill the next older page. Sort and limit
// run in Mongo on the "Open time" index the pipeline maintains.
func (s *Store) Candles(ctx context.Context, name string, before *float64, limit int) (*CandlePage, error) {
	ds, err := s.loadDatastore(ctx, name)
	if err != nil {
		return nil, err
	}
	coll := s.marketCollection(ds.TimeFrame.CandleColl)

	var first candleDoc
	err = coll.FindOne(ctx, bson.M{},
		options.FindOne().SetSort(bson.D{{Key: openTimeField, Value: 1}})).Decode(&first)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return &CandlePage{Candles: []Candle{}}, nil
	}
	if err != nil {
		return nil, err
	}

	filter := bson.M{}
	if before != nil {
		filter = bson.M{openTimeField: bson.M{"$lt": *before}}
	}
	cursor, err := coll.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: openTimeField, Value: -1}}).
		SetLimit(int64(EffectiveCandleLimit(limit))))
	if err != nil {
		return nil, err
	}
	desc, err := decodeCandles(ctx, cursor)
	if err != nil {
		return nil, err
	}
	// The query is newest-first; reverse to ascending for the chart.
	data := make([]Candle, len(desc))
	for i := range desc {
		data[len(desc)-1-i] = desc[i]
	}
	hasMore := len(data) > 0 && data[0].OpenTime > first.OpenTime
	return &CandlePage{Candles: data, HasMore: hasMore, Earliest: first.OpenTime}, nil
}
