package bigint

import (
	"database/sql/driver"
	"errors"
	"math/big"
	"strconv"
)

const base10 = 10

var (
	// ErrInvalid is returned for text or a database value that is not a
	// base-10 integer. The rejected input is never part of the error.
	ErrInvalid = errors.New("bigint: invalid integer")

	// ErrNegative is returned when a negative value is offered to a [Uint].
	ErrNegative = errors.New("bigint: negative integer")
)

// view returns v, or a fresh zero when v is nil. The result is read-only.
func view(v *big.Int) *big.Int {
	if v == nil {
		return new(big.Int)
	}

	return v
}

func sign(v *big.Int) int {
	if v == nil {
		return 0
	}

	return v.Sign()
}

func cmp(a, b *big.Int) int {
	return view(a).Cmp(view(b))
}

func str(v *big.Int) string {
	if v == nil {
		return "0"
	}

	return v.String()
}

func clone(v *big.Int) *big.Int {
	return new(big.Int).Set(view(v))
}

// norm returns v, or nil when v is zero, so every zero has one internal form.
func norm(v *big.Int) *big.Int {
	if v.Sign() == 0 {
		return nil
	}

	return v
}

// parse reads s as base-10, with the rule of [big.Int.SetString].
func parse(s string) (*big.Int, error) {
	v, ok := new(big.Int).SetString(s, base10)
	if !ok {
		return nil, ErrInvalid
	}

	return norm(v), nil
}

// scanSource converts a database/sql source to decimal text. A nil source is
// the second result.
func scanSource(src any) (string, bool, error) {
	switch typed := src.(type) {
	case nil:
		return "", true, nil
	case string:
		return typed, false, nil
	case []byte:
		return string(typed), false, nil
	case int64:
		return strconv.FormatInt(typed, base10), false, nil
	default:
		return "", false, ErrInvalid
	}
}

func valuerOf(v *big.Int) (driver.Value, error) {
	return str(v), nil
}

func bitLen(v *big.Int) int {
	if v == nil {
		return 0
	}

	return v.BitLen()
}
