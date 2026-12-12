# Changelog

Notable changes to `bigint`. Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/);
versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## 0.1.0 — 2026-12-12

Initial release.

### Added

- `Uint.Mul`, `Int.Mul` and `UintFromBytes` (big-endian unsigned bytes).
- `Uint` and `Int`, immutable arbitrary-precision integers over `math/big`
  whose zero value is a valid 0 and which cannot be compared with `==`.
- `NewUint`, `ParseUint`, `FromUint64`, `FromBig`, `ParseInt`, `FromInt64`,
  `ErrInvalid` and `ErrNegative`.
- `String`, `Big`, `Sign`, `IsZero`, `Cmp`, `Equal`, `BitLen`, `Add`, `Sub`,
  `Neg`, `Uint64`, `Int64`, `Uint.Int`, `Int.Uint` and `Uint.Humanize`.
- Text, JSON and `database/sql` codecs that encode as a `*big.Int` does.
- `ErrInvalid` and `ErrNegative` are returned as they are, never wrapped, and the
  error never contains the rejected input.
- Every zero has one internal form, so `reflect.DeepEqual` agrees with `Equal` on zero.
