package marketbook

import (
	"testing"
	"time"
)

func TestOrderBookStaleness(t *testing.T) {
	now := time.UnixMilli(1_800_000_000_000)
	for _, tt := range []struct {
		name, status string
		age          time.Duration
		stale        bool
		ageMs        float64
	}{
		{"just written", "live", time.Second, false, 1000},
		{"at the limit", "live", orderBookFresh, false, 5000},
		{"collector died", "live", orderBookFresh + time.Millisecond, true, 5001},
		{"feed lost", "reconnecting", 0, true, 0},
		{"collector stopped", "stopped", time.Second, true, 1000},
		{"stamped slightly ahead of us", "live", -time.Second, false, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := withAge(OrderBook{Status: tt.status, ReceivedAt: float64(now.Add(-tt.age).UnixMilli())}, now)
			if got.Stale != tt.stale || got.AgeMs != tt.ageMs {
				t.Errorf("stale = %t, age = %v ms; want %t, %v", got.Stale, got.AgeMs, tt.stale, tt.ageMs)
			}
		})
	}
}

func TestIsCrypto(t *testing.T) {
	for name, want := range map[string]bool{
		"BTCUSDT": true, "AAPL": false, "USDT": false, "USDTBTC": false, "btcusdt": false, "": false,
	} {
		if got := IsCrypto(name); got != want {
			t.Errorf("IsCrypto(%q) = %t, want %t", name, got, want)
		}
	}
}
