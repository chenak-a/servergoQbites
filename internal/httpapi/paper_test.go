package httpapi

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/chenak/hackernews/graph"
	"github.com/chenak/hackernews/paper"
)

type paperAccounts struct{}

func (paperAccounts) PaperBot(context.Context) (*paper.PaperBot, error) {
	bot := (paper.PaperBot{Equity: 123, Slots: []*paper.PaperSlot{{Symbol: "BTC"}}}).WithNonNilLists()
	return &bot, nil
}

func (paperAccounts) PaperChallenger(context.Context) (*paper.PaperBot, error) {
	return nil, nil
}

func TestPaperGraphQLResponse(t *testing.T) {
	h := New(graph.WithPaper(&graph.Resolver{}, paperAccounts{}), nil, nil, false)
	rec := postQuery(t, h, `{ paperBot { equity slots { symbol levels { source } replay { side } } trades { symbol } curve { day } } paperChallenger { equity } }`, nil)
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"data": map[string]any{
		"paperBot": map[string]any{
			"equity": float64(123), "slots": []any{map[string]any{"symbol": "BTC", "levels": []any{}, "replay": []any{}}},
			"trades": []any{}, "curve": []any{},
		},
		"paperChallenger": nil,
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("response = %s; want %#v", rec.Body, want)
	}
}
