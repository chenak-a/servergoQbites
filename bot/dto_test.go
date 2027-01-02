package bot

import (
	"testing"

	"go.mongodb.org/mongo-driver/bson"
)

func decodeBot(t *testing.T, doc bson.M) botDoc {
	t.Helper()
	raw, err := bson.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var b botDoc
	if err := bson.Unmarshal(raw, &b); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestBotDecodesValidationAsThePipelineWritesIt(t *testing.T) {
	b := decodeBot(t, bson.M{
		"stance": "RISK_ON",
		"validation": bson.M{
			"nTrials":        int32(128),
			"periodsPerYear": int32(365),
			"scorecards": bson.A{bson.M{
				"name": "bot", "sharpe": 1.05, "maxDd": -0.78, "longestUnderwaterDays": int32(1116),
				"beatsHoldPAdj": 1.0,
			}},
			"stress":  bson.A{bson.M{"start": int64(1513382400), "end": int64(1544832000), "depth": -0.84}},
			"signals": bson.A{bson.M{"kind": "zbuy", "events": int32(50), "hits": int32(18), "ciLow": 0.24}},
			"sensitivity": bson.M{
				"base": bson.M{"mult": 136.7, "sharpe": 1.05, "maxDd": -0.78},
				"rows": bson.A{bson.M{"param": "swing_stop", "factor": 1.25, "mult": 206.2}},
			},
			"integrity": bson.M{"logged": int32(145), "backfilled": int32(144), "live": int32(1), "firstLoggedMs": int64(1792123912020)},
		},
	})
	v := b.toModel().Validation
	if v == nil || v.NTrials != 128 || len(v.Scorecards) != 1 || v.Scorecards[0].LongestUnderwaterDays != 1116 {
		t.Fatalf("scorecards not decoded: %+v", v)
	}
	if v.Stress[0].Start != 1513382400 || v.Stress[0].Returns == nil {
		t.Fatalf("stress window not decoded with non-nil returns: %+v", v.Stress[0])
	}
	if v.Signals[0].Hits != 18 || v.Sensitivity.Rows[0].Mult != 206.2 || v.Integrity.Backfilled != 144 {
		t.Fatalf("nested sections not decoded: %+v", v)
	}
}

func TestIntegrityOnlyValidationHasEmptyLists(t *testing.T) {
	v := decodeBot(t, bson.M{"validation": bson.M{"integrity": bson.M{"logged": int32(3)}}}).toModel().Validation
	if v == nil || v.Scorecards == nil || v.Stress == nil || v.Signals == nil || v.Integrity.Logged != 3 {
		t.Fatalf("want empty non-nil lists, got %+v", v)
	}
}

func TestBotWithoutValidationServesNull(t *testing.T) {
	if v := decodeBot(t, bson.M{"stance": "CASH"}).toModel().Validation; v != nil {
		t.Fatalf("want nil validation, got %+v", v)
	}
}

func TestBotSeriesAreWidenedAndNeverNullInStrategies(t *testing.T) {
	b := botDoc{Time: []int64{1513382400}, Strategies: []paperStrategyDoc{{Name: "ema200"}}}.toModel()
	if len(b.T) != 1 || b.T[0] != 1513382400 {
		t.Errorf("t = %v", b.T)
	}
	if s := b.Strategies[0]; s.Name != "ema200" || s.Equity == nil || s.Position == nil {
		t.Errorf("want non-nil series, got %+v", s)
	}
}
