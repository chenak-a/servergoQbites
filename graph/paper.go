package graph

import (
	"context"

	"github.com/chenak/hackernews/graph/generated"
	"github.com/chenak/hackernews/graph/model"
)

// WithPaper overrides practice-account queries independently of other
// capabilities. A nil reader leaves the original root unchanged.
func WithPaper(root generated.ResolverRoot, paper PaperReader) generated.ResolverRoot {
	if paper == nil {
		return root
	}
	return paperRoot{ResolverRoot: root, paper: paper}
}

type paperRoot struct {
	generated.ResolverRoot
	paper PaperReader
}

func (r paperRoot) Query() generated.QueryResolver {
	return paperQuery{QueryResolver: r.ResolverRoot.Query(), paper: r.paper}
}

type paperQuery struct {
	generated.QueryResolver
	paper PaperReader
}

func (r paperQuery) PaperBot(ctx context.Context) (*model.PaperBot, error) {
	return r.paper.PaperBot(ctx)
}

func (r paperQuery) PaperChallenger(ctx context.Context) (*model.PaperBot, error) {
	return r.paper.PaperChallenger(ctx)
}
