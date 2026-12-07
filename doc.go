// Package bigint provides immutable arbitrary-precision integer values over
// [math/big].
//
// [Uint] is a non-negative integer: amounts, balances, fees, supplies. [Int] is
// a signed one: deltas and differences. Both hold a *big.Int that is never
// exposed and never shared:
//
//   - The zero value is a valid 0. A nil pointer inside means zero, so there
//     is no nil state to guard against and no third state beside "unset" and
//     "set" when the value sits inside a nullable wrapper such as
//     null.Null[Uint].
//   - Values are immutable. Constructors copy their input and [Uint.Big] and
//     [Int.Big] return copies, so no caller can change a value another holds.
//   - Values cannot be compared with ==: that would compare pointers. The
//     types are deliberately non-comparable, so the compiler rejects it. Use
//     Equal or Cmp.
//
// Encodings are those of a bare *big.Int: [Uint.String] and text are the
// decimal digits, JSON is a number with the same digits, and SQL is a decimal
// string suitable for a numeric column. Decoding accepts base 10 only. Parsing
// is exactly [math/big.Int.SetString] with base 10, so a sign, a leading plus
// and leading zeros are accepted; the negative-zero spelling "-0" is zero.
package bigint
