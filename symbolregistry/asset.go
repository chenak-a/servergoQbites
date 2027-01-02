package symbolregistry

import (
	"context"

	"github.com/chenak/hackernews/assetregistry"
)

// These aliases preserve the original registry metadata model names.
type Asset = assetregistry.Asset
type TimeFrame = assetregistry.TimeFrame
type GainLose = assetregistry.GainLose

// Asset looks up one registry document. A missing asset returns
// mongo.ErrNoDocuments; owner holdings are not consulted.
func (s *Store) Asset(ctx context.Context, name string) (Asset, error) {
	return assetregistry.NewStore(s.market).Asset(ctx, name)
}
