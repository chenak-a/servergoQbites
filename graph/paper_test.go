package graph

import (
	"context"
	"errors"
	"testing"

	"github.com/chenak/hackernews/graph/model"
)

type paperCapabilityReader struct {
	bot        *model.PaperBot
	challenger *model.PaperBot
	ctx        context.Context
	err        error
}

func (p *paperCapabilityReader) PaperBot(ctx context.Context) (*model.PaperBot, error) {
	p.ctx = ctx
	return p.bot, p.err
}

func (p *paperCapabilityReader) PaperChallenger(ctx context.Context) (*model.PaperBot, error) {
	p.ctx = ctx
	return p.challenger, p.err
}

func TestPaperResolverCapabilityAndLegacyFallback(t *testing.T) {
	modern := &paperCapabilityReader{
		bot:        &model.PaperBot{Equity: 10},
		challenger: &model.PaperBot{Equity: 20},
	}
	legacy := &paperCapabilityReader{
		bot:        &model.PaperBot{Equity: 30},
		challenger: &model.PaperBot{Equity: 40},
	}
	resolver := &Resolver{Paper: legacy}
	root := WithPaper(resolver, modern)
	ctx := context.WithValue(context.Background(), struct{}{}, "request")

	if got, err := root.Query().PaperBot(ctx); err != nil || got != modern.bot || modern.ctx != ctx || legacy.ctx != nil {
		t.Fatalf("paper bot = %+v, error = %v", got, err)
	}
	if got, err := root.Query().PaperChallenger(ctx); err != nil || got != modern.challenger || modern.ctx != ctx || legacy.ctx != nil {
		t.Fatalf("paper challenger = %+v, error = %v", got, err)
	}

	modern.err = errors.New("paper account unavailable")
	if _, err := root.Query().PaperBot(ctx); !errors.Is(err, modern.err) {
		t.Fatalf("paper bot error = %v", err)
	}
	if _, err := root.Query().PaperChallenger(ctx); !errors.Is(err, modern.err) {
		t.Fatalf("paper challenger error = %v", err)
	}

	fallback := WithPaper(resolver, nil).Query()
	if got, err := fallback.PaperBot(ctx); err != nil || got != legacy.bot || legacy.ctx != ctx {
		t.Fatalf("legacy paper bot = %+v, error = %v", got, err)
	}
	if got, err := fallback.PaperChallenger(ctx); err != nil || got != legacy.challenger || legacy.ctx != ctx {
		t.Fatalf("legacy paper challenger = %+v, error = %v", got, err)
	}
}
