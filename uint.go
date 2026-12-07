package bigint

import (
	"database/sql/driver"
	"math/big"
	"strings"

	"github.com/gokern/werr/v2"
)

// Uint is an immutable non-negative integer of any size. The zero value is 0.
// A Uint cannot be compared with ==; use [Uint.Equal] or [Uint.Cmp].
//
//nolint:recvcheck // Scan and the Unmarshal methods decode in place; the rest are values.
type Uint struct {
	_ [0]func()
	v *big.Int
}

// NewUint returns the value of v. It copies v. A nil or negative v is
// [ErrNegative].
func NewUint(v *big.Int) (Uint, error) {
	if v == nil || v.Sign() < 0 {
		return Uint{v: nil}, werr.Wrap(ErrNegative)
	}

	return Uint{v: norm(new(big.Int).Set(v))}, nil
}

// ParseUint reads a base-10 integer with the rule of [big.Int.SetString]: an
// optional sign, then digits, with leading zeros allowed. Text that is not an
// integer is [ErrInvalid]; a negative value is [ErrNegative]. "-0" is zero.
func ParseUint(s string) (Uint, error) {
	parsed, err := parse(s)
	if err != nil {
		return Uint{v: nil}, err
	}

	if sign(parsed) < 0 {
		return Uint{v: nil}, werr.Wrap(ErrNegative)
	}

	return Uint{v: parsed}, nil
}

// UintFromBytes returns the value of b read as a big-endian unsigned integer.
// Nil and empty input are zero; leading zero bytes are ignored.
func UintFromBytes(b []byte) Uint {
	return Uint{v: norm(new(big.Int).SetBytes(b))}
}

// FromUint64 returns the Uint with the value n.
func FromUint64(n uint64) Uint {
	if n == 0 {
		return Uint{v: nil}
	}

	return Uint{v: new(big.Int).SetUint64(n)}
}

// String returns the decimal digits.
func (u Uint) String() string { return str(u.v) }

// Big returns a copy of the value.
func (u Uint) Big() *big.Int { return clone(u.v) }

// Sign returns 0 for zero and 1 otherwise.
func (u Uint) Sign() int { return sign(u.v) }

// IsZero reports whether the value is 0. It supports `json:",omitzero"`.
func (u Uint) IsZero() bool { return sign(u.v) == 0 }

// Cmp returns -1, 0 or +1 as u is less than, equal to or greater than o.
func (u Uint) Cmp(o Uint) int { return cmp(u.v, o.v) }

// Equal reports whether u and o have the same value.
func (u Uint) Equal(o Uint) bool { return cmp(u.v, o.v) == 0 }

// BitLen returns the length of the value in bits; 0 for zero.
func (u Uint) BitLen() int { return bitLen(u.v) }

// Uint64 returns the value as a uint64 and whether it fits.
func (u Uint) Uint64() (uint64, bool) {
	if u.v == nil {
		return 0, true
	}

	return u.v.Uint64(), u.v.IsUint64()
}

// Add returns u + o.
func (u Uint) Add(o Uint) Uint {
	return Uint{v: norm(new(big.Int).Add(view(u.v), view(o.v)))}
}

// Sub returns u - o, which is negative when o is greater.
func (u Uint) Sub(o Uint) Int {
	return Int{v: norm(new(big.Int).Sub(view(u.v), view(o.v)))}
}

// Mul returns u * o.
func (u Uint) Mul(o Uint) Uint {
	return Uint{v: norm(new(big.Int).Mul(view(u.v), view(o.v)))}
}

// Int returns the same value as a signed [Int].
func (u Uint) Int() Int {
	return Int{v: u.v}
}

// Humanize writes the value divided by 10^decimals as decimal text: the
// fraction has no trailing zeros and the point is omitted for a whole number.
// With decimals 0 it is [Uint.String].
func (u Uint) Humanize(decimals uint) string {
	digits := u.String()
	if decimals == 0 {
		return digits
	}

	n := int(decimals)
	if len(digits) <= n {
		digits = strings.Repeat("0", n-len(digits)+1) + digits
	}

	whole, frac := digits[:len(digits)-n], strings.TrimRight(digits[len(digits)-n:], "0")
	if frac == "" {
		return whole
	}

	return whole + "." + frac
}

// MarshalText implements [encoding.TextMarshaler]: the decimal digits.
func (u Uint) MarshalText() ([]byte, error) {
	return []byte(u.String()), nil
}

// UnmarshalText implements [encoding.TextUnmarshaler] with [ParseUint].
func (u *Uint) UnmarshalText(text []byte) error {
	parsed, err := ParseUint(string(text))
	if err != nil {
		return err
	}

	*u = parsed

	return nil
}

// MarshalJSON implements [json.Marshaler]: a number with the decimal digits,
// as for a *big.Int.
func (u Uint) MarshalJSON() ([]byte, error) {
	return []byte(u.String()), nil
}

// UnmarshalJSON implements [json.Unmarshaler]. It reads a number; null leaves
// the value unchanged.
func (u *Uint) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	return u.UnmarshalText(data)
}

// Value implements [driver.Valuer]: the decimal digits as a string, which a
// numeric column accepts. It never returns NULL.
func (u Uint) Value() (driver.Value, error) { return valuerOf(u.v) }

// Scan implements [sql.Scanner]. It reads a string, []byte or int64 as
// [ParseUint] does. A NULL source is zero; model an absent value with a
// nullable wrapper.
func (u *Uint) Scan(src any) error {
	text, isNil, err := scanSource(src)
	if err != nil {
		return err
	}

	if isNil {
		*u = Uint{v: nil}

		return nil
	}

	return u.UnmarshalText([]byte(text))
}
