// Package assetclass contains the shared market-symbol classification rule.
package assetclass

// IsCrypto reports whether a symbol is a crypto pair quoted in USDT.
func IsCrypto(name string) bool {
	const quote = "USDT"
	return len(name) > len(quote) && name[len(name)-len(quote):] == quote
}
