# `bigint`: immutable big integers for Go

[![CI](https://github.com/gokern/bigint/actions/workflows/ci.yml/badge.svg)](https://github.com/gokern/bigint/actions/workflows/ci.yml)
[![Lint](https://github.com/gokern/bigint/actions/workflows/lint.yml/badge.svg)](https://github.com/gokern/bigint/actions/workflows/lint.yml)
[![CodeQL](https://github.com/gokern/bigint/actions/workflows/codeql.yml/badge.svg)](https://github.com/gokern/bigint/actions/workflows/codeql.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gokern/bigint.svg)](https://pkg.go.dev/github.com/gokern/bigint)
[![License](https://img.shields.io/github/license/gokern/bigint)](LICENSE)

`bigint.Uint` and `bigint.Int` are value types over `math/big` for amounts,
balances, fees and deltas that do not fit `int64`. A `*big.Int` field has a nil
state, shares memory when copied and compares by pointer. These types have none
of that: the zero value is a valid `0`, a copy cannot change the original, and
`==` does not compile.

## Quick start

```sh
go get github.com/gokern/bigint
```

Requires Go 1.26+.

```go
fee, err := bigint.ParseUint("21000")
if err != nil {
    return err
}

var balance bigint.Uint // a valid 0, nothing to initialise
left := balance.Sub(fee) // bigint.Int: -21000
```

## Usage

| Type | Holds | Use for |
|---|---|---|
| `Uint` | non-negative integers | amounts, balances, fees, supplies |
| `Int` | signed integers | deltas, differences |

Construction and conversion:

| Function | Result |
|---|---|
| `NewUint(*big.Int)` | copies the value; nil or negative is `ErrNegative` |
| `ParseUint(s)` | base 10, the rule of `big.Int.SetString`: optional sign, leading zeros allowed, `-0` is zero; negative is `ErrNegative`, other text is `ErrInvalid` |
| `FromUint64(n)` | |
| `FromBig(*big.Int)` | copies; nil is zero |
| `ParseInt(s)` | like `ParseUint`, signed |
| `FromInt64(n)` | |
| `Big()` | a copy of the value, never the internal pointer |

Methods on both types: `String`, `Sign`, `IsZero`, `Cmp`, `Equal`, `BitLen`,
`Add`, `Sub`, and `Uint64` or `Int64` with a fit flag. `Uint.Sub` returns an
`Int`, so a difference cannot underflow. `Int` adds `Neg` and `Uint()` (an
error for a negative value); `Uint` adds `Int()` and `Humanize(decimals)`,
which divides by `10^decimals` and prints the value without trailing zeros.

Compare with `Equal` or `Cmp`. Using `==` on a `Uint`, an `Int` or a struct that
contains one is a compile error.

Inside a nullable wrapper the zero value stays a valid value and "unknown" is
the wrapper's job: `null.Null[bigint.Uint]` from
[`gokern/null`](https://github.com/gokern/null) has two states, not three.

### Encodings

The bytes are those of a `*big.Int` holding the same number.

| Boundary | Form |
|---|---|
| `String`, `MarshalText` | decimal digits, `-` for a negative `Int` |
| `MarshalJSON` | a JSON number with the same digits (not a string) |
| `driver.Valuer` | the decimal string, accepted by a `numeric` column; never `NULL` |

Decoding accepts base 10 only. `UnmarshalText` and `UnmarshalJSON` apply
`ParseUint` or `ParseInt`; `null` in JSON leaves the value unchanged.
`Scan` reads a `string`, `[]byte` or `int64` the same way and treats a `NULL`
source as zero, so model a nullable column with a nullable wrapper at the
query boundary. Anything else, a `float64` included, is `ErrInvalid`.
Errors never contain the rejected input.

## Development

```sh
mise install     # pins golangci-lint and govulncheck
mise run check   # lint, tidy, race tests, govulncheck
```

## Links

- [API reference](https://pkg.go.dev/github.com/gokern/bigint)
- [Changelog](CHANGELOG.md)

## License

MIT, see [LICENSE](LICENSE).
