// Package querylimits holds the shared bounds used to load and price API data.
package querylimits

const (
	// DefaultCandles is used when a caller requests no candles or fewer.
	DefaultCandles = 1500
	// MaxCandles caps the candles one query field loads.
	MaxCandles = 5000
	// MaxPaperRows caps the trades and days of the practice-account curve.
	MaxPaperRows = 500
	// MaxGuardPoints caps points of the live guard curve.
	MaxGuardPoints = 10_000
)

// Candles returns the effective page size used by both storage and query cost.
func Candles(limit int) int {
	if limit <= 0 {
		return DefaultCandles
	}
	return min(limit, MaxCandles)
}
