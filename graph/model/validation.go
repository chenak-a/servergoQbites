package model

// Validation and its parts are stored by the pipeline exactly as served, so
// these structs are bound to the GraphQL types (gqlgen.yml autobind) and
// decoded straight from the bot document.

type Validation struct {
	NTrials        int              `json:"nTrials" bson:"nTrials"`
	PeriodsPerYear int              `json:"periodsPerYear" bson:"periodsPerYear"`
	Scorecards     []*Scorecard     `json:"scorecards" bson:"scorecards"`
	Stress         []*StressWindow  `json:"stress" bson:"stress"`
	Signals        []*SignalHitRate `json:"signals" bson:"signals"`
	Sensitivity    *Sensitivity     `json:"sensitivity,omitempty" bson:"sensitivity,omitempty"`
	Integrity      *SignalIntegrity `json:"integrity,omitempty" bson:"integrity,omitempty"`
}

// WithNonNilLists replaces missing lists with empty ones: they are non-null in
// the schema, and a document holding only the integrity audit has none.
func (v *Validation) WithNonNilLists() *Validation {
	if v == nil {
		return nil
	}
	out := *v
	if out.Scorecards == nil {
		out.Scorecards = []*Scorecard{}
	}
	if out.Stress == nil {
		out.Stress = []*StressWindow{}
	}
	for _, s := range out.Stress {
		if s.Returns == nil {
			s.Returns = []*NamedValue{}
		}
	}
	if out.Signals == nil {
		out.Signals = []*SignalHitRate{}
	}
	if out.Sensitivity != nil && out.Sensitivity.Rows == nil {
		out.Sensitivity.Rows = []*SweepRow{}
	}
	return &out
}

type Scorecard struct {
	Name                  string  `json:"name" bson:"name"`
	Mult                  float64 `json:"mult" bson:"mult"`
	Cagr                  float64 `json:"cagr" bson:"cagr"`
	Sharpe                float64 `json:"sharpe" bson:"sharpe"`
	Sortino               float64 `json:"sortino" bson:"sortino"`
	MaxDd                 float64 `json:"maxDd" bson:"maxDd"`
	Calmar                float64 `json:"calmar" bson:"calmar"`
	UnderwaterPct         float64 `json:"underwaterPct" bson:"underwaterPct"`
	LongestUnderwaterDays int     `json:"longestUnderwaterDays" bson:"longestUnderwaterDays"`
	UpCapture             float64 `json:"upCapture" bson:"upCapture"`
	DownCapture           float64 `json:"downCapture" bson:"downCapture"`
	DeflatedSharpe        float64 `json:"deflatedSharpe" bson:"deflatedSharpe"`
	BeatsHoldP            float64 `json:"beatsHoldP" bson:"beatsHoldP"`
	BeatsHoldPAdj         float64 `json:"beatsHoldPAdj" bson:"beatsHoldPAdj"`
	Exposure              float64 `json:"exposure" bson:"exposure"`
	CostPerSide           float64 `json:"costPerSide" bson:"costPerSide"`
}

type StressWindow struct {
	Start   float64       `json:"start" bson:"start"`
	End     float64       `json:"end" bson:"end"`
	Depth   float64       `json:"depth" bson:"depth"`
	Returns []*NamedValue `json:"returns" bson:"returns"`
}

type NamedValue struct {
	Name  string  `json:"name" bson:"name"`
	Value float64 `json:"value" bson:"value"`
}

type SignalHitRate struct {
	Kind     string  `json:"kind" bson:"kind"`
	Events   int     `json:"events" bson:"events"`
	Hits     int     `json:"hits" bson:"hits"`
	Rate     float64 `json:"rate" bson:"rate"`
	CiLow    float64 `json:"ciLow" bson:"ciLow"`
	CiHigh   float64 `json:"ciHigh" bson:"ciHigh"`
	BaseRate float64 `json:"baseRate" bson:"baseRate"`
	Pending  int     `json:"pending" bson:"pending"`
}

type Sensitivity struct {
	Base            *SweepResult `json:"base" bson:"base"`
	Rows            []*SweepRow  `json:"rows" bson:"rows"`
	SharpeMin       float64      `json:"sharpeMin" bson:"sharpeMin"`
	SharpeMax       float64      `json:"sharpeMax" bson:"sharpeMax"`
	WorstMultChange float64      `json:"worstMultChange" bson:"worstMultChange"`
}

type SweepResult struct {
	Mult   float64 `json:"mult" bson:"mult"`
	Sharpe float64 `json:"sharpe" bson:"sharpe"`
	MaxDd  float64 `json:"maxDd" bson:"maxDd"`
}

type SweepRow struct {
	Param  string  `json:"param" bson:"param"`
	Factor float64 `json:"factor" bson:"factor"`
	Value  float64 `json:"value" bson:"value"`
	Mult   float64 `json:"mult" bson:"mult"`
	Sharpe float64 `json:"sharpe" bson:"sharpe"`
	MaxDd  float64 `json:"maxDd" bson:"maxDd"`
}

type SignalIntegrity struct {
	Logged        int     `json:"logged" bson:"logged"`
	Live          int     `json:"live" bson:"live"`
	Backfilled    int     `json:"backfilled" bson:"backfilled"`
	Late          int     `json:"late" bson:"late"`
	Vanished      int     `json:"vanished" bson:"vanished"`
	FirstLoggedMs float64 `json:"firstLoggedMs" bson:"firstLoggedMs"`
	LiveSinceMs   float64 `json:"liveSinceMs" bson:"liveSinceMs"`
}
