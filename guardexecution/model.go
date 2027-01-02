// Package guardexecution defines the paper-bot execution records shared by
// Fall Guard accounts and owner holding live views.
package guardexecution

type GuardOrder struct {
	Symbol string  `json:"symbol" bson:"symbol"`
	Side   string  `json:"side" bson:"side"`
	Value  float64 `json:"value" bson:"value"`
	Reason string  `json:"reason" bson:"reason"`
	At     float64 `json:"at" bson:"at"`
}

type GuardTrade struct {
	Symbol string   `json:"symbol" bson:"symbol"`
	Side   string   `json:"side" bson:"side"`
	T      float64  `json:"t" bson:"t"`
	Price  float64  `json:"price" bson:"price"`
	Value  float64  `json:"value" bson:"value"`
	Fee    float64  `json:"fee" bson:"fee"`
	Reason string   `json:"reason" bson:"reason"`
	Gain   *float64 `json:"gain" bson:"gain"`
}
