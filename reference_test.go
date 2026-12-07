package bigint_test

import (
	"math/big"
	"strings"
)

// referenceAccepts is the acceptance rule these types replace: the decimal
// text parse of a non-negative amount, kept here verbatim so the tests pin
// every spelling it admits.
func referenceAccepts(s string) (*big.Int, bool) {
	value, ok := new(big.Int).SetString(s, 10)
	if !ok || value.Sign() < 0 {
		return nil, false
	}

	return value, true
}

// referenceHumanize is the division through big.Rat that Uint.Humanize
// replaces.
func referenceHumanize(value *big.Int, decimals int) string {
	if decimals == 0 {
		return value.String()
	}

	divisor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	result := new(big.Rat).Quo(new(big.Rat).SetInt(value), new(big.Rat).SetInt(divisor))
	str := result.FloatString(decimals)

	if !strings.Contains(str, ".") {
		return str
	}

	str = strings.TrimRight(str, "0")

	return strings.TrimRight(str, ".")
}
