package bigint

import (
	"database/sql/driver"
	"math/big"

	"github.com/gokern/werr/v2"
)

// Int is an immutable signed integer of any size. The zero value is 0. An Int
// cannot be compared with ==; use [Int.Equal] or [Int.Cmp].
//
//nolint:recvcheck // Scan and the Unmarshal methods decode in place; the rest are values.
type Int struct {
	_ [0]func()
	v *big.Int
}

// FromBig returns the value of v. It copies v; nil is zero.
func FromBig(v *big.Int) Int {
	if v == nil {
		return Int{v: nil}
	}

	return Int{v: norm(new(big.Int).Set(v))}
}

// ParseInt reads a base-10 integer with the rule of [big.Int.SetString]: an
// optional sign, then digits, with leading zeros allowed. Text that is not an
// integer is [ErrInvalid].
func ParseInt(s string) (Int, error) {
	parsed, err := parse(s)
	if err != nil {
		return Int{v: nil}, err
	}

	return Int{v: parsed}, nil
}

// FromInt64 returns the Int with the value n.
func FromInt64(n int64) Int {
	if n == 0 {
		return Int{v: nil}
	}

	return Int{v: big.NewInt(n)}
}

// String returns the decimal digits, with a leading minus for a negative value.
func (i Int) String() string { return str(i.v) }

// Big returns a copy of the value.
func (i Int) Big() *big.Int { return clone(i.v) }

// Sign returns -1, 0 or +1.
func (i Int) Sign() int { return sign(i.v) }

// IsZero reports whether the value is 0. It supports `json:",omitzero"`.
func (i Int) IsZero() bool { return sign(i.v) == 0 }

// Cmp returns -1, 0 or +1 as i is less than, equal to or greater than o.
func (i Int) Cmp(o Int) int { return cmp(i.v, o.v) }

// Equal reports whether i and o have the same value.
func (i Int) Equal(o Int) bool { return cmp(i.v, o.v) == 0 }

// BitLen returns the length of the absolute value in bits; 0 for zero.
func (i Int) BitLen() int { return bitLen(i.v) }

// Int64 returns the value as an int64 and whether it fits.
func (i Int) Int64() (int64, bool) {
	if i.v == nil {
		return 0, true
	}

	return i.v.Int64(), i.v.IsInt64()
}

// Add returns i + o.
func (i Int) Add(o Int) Int {
	return Int{v: norm(new(big.Int).Add(view(i.v), view(o.v)))}
}

// Sub returns i - o.
func (i Int) Sub(o Int) Int {
	return Int{v: norm(new(big.Int).Sub(view(i.v), view(o.v)))}
}

// Mul returns i * o.
func (i Int) Mul(o Int) Int {
	return Int{v: norm(new(big.Int).Mul(view(i.v), view(o.v)))}
}

// Neg returns -i.
func (i Int) Neg() Int {
	return Int{v: norm(new(big.Int).Neg(view(i.v)))}
}

// Uint returns the same value as a [Uint]; a negative value is [ErrNegative].
func (i Int) Uint() (Uint, error) {
	if sign(i.v) < 0 {
		return Uint{}, werr.Wrap(ErrNegative)
	}

	return Uint{v: i.v}, nil
}

// MarshalText implements [encoding.TextMarshaler]: the decimal digits.
func (i Int) MarshalText() ([]byte, error) {
	return []byte(i.String()), nil
}

// UnmarshalText implements [encoding.TextUnmarshaler] with [ParseInt].
func (i *Int) UnmarshalText(text []byte) error {
	parsed, err := ParseInt(string(text))
	if err != nil {
		return err
	}

	*i = parsed

	return nil
}

// MarshalJSON implements [json.Marshaler]: a number with the decimal digits,
// as for a *big.Int.
func (i Int) MarshalJSON() ([]byte, error) {
	return []byte(i.String()), nil
}

// UnmarshalJSON implements [json.Unmarshaler]. It reads a number; null leaves
// the value unchanged.
func (i *Int) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	return i.UnmarshalText(data)
}

// Value implements [driver.Valuer]: the decimal digits as a string, which a
// numeric column accepts. It never returns NULL.
func (i Int) Value() (driver.Value, error) { return valuerOf(i.v) }

// Scan implements [sql.Scanner]. It reads a string, []byte or int64 as
// [ParseInt] does. A NULL source is zero; model an absent value with a
// nullable wrapper.
func (i *Int) Scan(src any) error {
	text, isNil, err := scanSource(src)
	if err != nil {
		return err
	}

	if isNil {
		*i = Int{v: nil}

		return nil
	}

	return i.UnmarshalText([]byte(text))
}
