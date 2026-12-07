package bigint_test

import (
	"bytes"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"math"
	"math/big"
	"reflect"
	"testing"

	"github.com/gokern/null"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gokern/bigint"
)

var (
	_ sql.Scanner   = (*bigint.Uint)(nil)
	_ driver.Valuer = bigint.Uint{}
	_ sql.Scanner   = (*bigint.Int)(nil)
	_ driver.Valuer = bigint.Int{}
)

const (
	max256     = "115792089237316195423570985008687907853269984665640564039457584007913129639935"
	fraction   = "1.5"
	numeric78  = "999999999999999999999999999999999999999999999999999999999999999999999999999999"
	overUint64 = "18446744073709551616"
)

func mustUint(t *testing.T, s string) bigint.Uint {
	t.Helper()

	amount, err := bigint.ParseUint(s)
	require.NoError(t, err)

	return amount
}

func mustInt(t *testing.T, s string) bigint.Int {
	t.Helper()

	i, err := bigint.ParseInt(s)
	require.NoError(t, err)

	return i
}

func TestTypes_areNotComparable(t *testing.T) {
	t.Parallel()

	assert.False(t, reflect.TypeFor[bigint.Uint]().Comparable())
	assert.False(t, reflect.TypeFor[bigint.Int]().Comparable())
	assert.False(t, reflect.TypeFor[null.Null[bigint.Uint]]().Comparable())
}

func TestUint_zeroValueIsZero(t *testing.T) {
	t.Parallel()

	var amount bigint.Uint

	assert.Equal(t, "0", amount.String())
	assert.True(t, amount.IsZero())
	assert.Zero(t, amount.Sign())
	assert.Zero(t, amount.BitLen())
	assert.Equal(t, 0, amount.Big().Sign())
	assert.True(t, amount.Equal(bigint.FromUint64(0)))
	assert.True(t, amount.Equal(mustUint(t, "-0")))
	assert.Equal(t, "0", amount.Add(amount).String())
	assert.Equal(t, "0", amount.Sub(amount).String())

	n, ok := amount.Uint64()
	assert.True(t, ok)
	assert.Zero(t, n)
}

func TestNewUint_refusesNilAndNegative(t *testing.T) {
	t.Parallel()

	_, err := bigint.NewUint(nil)
	require.ErrorIs(t, err, bigint.ErrNegative)

	_, err = bigint.NewUint(big.NewInt(-1))
	require.ErrorIs(t, err, bigint.ErrNegative)

	amount, err := bigint.NewUint(new(big.Int))
	require.NoError(t, err)
	assert.True(t, amount.IsZero())
}

func TestUint_copiesAtTheBoundary(t *testing.T) {
	t.Parallel()

	input := big.NewInt(42)
	amount, err := bigint.NewUint(input)
	require.NoError(t, err)

	input.SetInt64(7)
	assert.Equal(t, "42", amount.String(), "constructor must copy its input")

	out := amount.Big()
	out.SetInt64(9)
	assert.Equal(t, "42", amount.String(), "Big must return left copy")

	sum := amount.Add(bigint.FromUint64(1))
	out2 := sum.Big()
	out2.SetInt64(0)
	assert.Equal(t, "43", sum.String())
	assert.Equal(t, "42", amount.String(), "Add must not change its receiver")

	copied := amount
	assert.True(t, copied.Equal(amount))
}

func TestParseUint_acceptsEverySpellingOfTheReferenceRule(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"", "0", "00", "007", "+5", "+0", "-0", "-00", "1", "-1", "--1", "+-1",
		" 1", "1 ", "1_000", "0x10", "0b1", "1e3", fraction, ".5", "5.", "abc", "٣",
		max256, "-" + max256, numeric78, overUint64,
	}

	for _, input := range inputs {
		want, ok := referenceAccepts(input)

		got, err := bigint.ParseUint(input)
		if !ok {
			require.Error(t, err, "%q", input)

			continue
		}

		require.NoError(t, err, "%q", input)
		assert.Equal(t, want.String(), got.String(), "%q", input)
	}
}

func TestParseUint_errorKinds(t *testing.T) {
	t.Parallel()

	_, err := bigint.ParseUint("abc")
	require.ErrorIs(t, err, bigint.ErrInvalid)
	assert.NotContains(t, err.Error(), "abc")

	_, err = bigint.ParseUint("-5")
	require.ErrorIs(t, err, bigint.ErrNegative)
	require.NotErrorIs(t, err, bigint.ErrInvalid)
}

func FuzzParseUint_matchesReferenceRule(f *testing.F) {
	for _, seed := range []string{"", "0", "-0", "+7", "007", "1_0", "0x1", "-3", max256, "1.0"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		want, ok := referenceAccepts(input)

		got, err := bigint.ParseUint(input)
		if !ok {
			require.Error(t, err)

			return
		}

		require.NoError(t, err)
		assert.Equal(t, want.String(), got.String())
	})
}

func TestUint_encodingsEqualBigInt(t *testing.T) {
	t.Parallel()

	for _, input := range []string{"0", "1", "10", "1000000", "18446744073709551615", overUint64, numeric78, max256} {
		ref, _ := new(big.Int).SetString(input, 10)
		amount := mustUint(t, input)

		refText, err := ref.MarshalText()
		require.NoError(t, err)
		refJSON, err := json.Marshal(ref)
		require.NoError(t, err)

		text, err := amount.MarshalText()
		require.NoError(t, err)
		encoded, err := json.Marshal(amount)
		require.NoError(t, err)
		value, err := amount.Value()
		require.NoError(t, err)

		assert.Equal(t, ref.String(), amount.String())
		assert.Equal(t, refText, text)
		assert.True(t, bytes.Equal(refJSON, encoded), "got %s, want %s", encoded, refJSON)
		assert.Equal(t, input, value, "the SQL form is the decimal string left numeric(78,0) takes")
	}
}

func TestUint_encodingGoldens(t *testing.T) {
	t.Parallel()

	amount := mustUint(t, "12345678901234567890")

	text, err := amount.MarshalText()
	require.NoError(t, err)
	assert.Equal(t, "12345678901234567890", string(text))

	encoded, err := json.Marshal(struct {
		Amount bigint.Uint `json:"amount"`
		Zero   bigint.Uint `json:"zero"`
		Omit   bigint.Uint `json:"omit,omitzero"`
	}{Amount: amount})
	require.NoError(t, err)
	assert.JSONEq(t, `{"amount":12345678901234567890,"zero":0}`, string(encoded))
	assert.Equal(t, `{"amount":12345678901234567890,"zero":0}`, string(encoded))

	value, err := bigint.Uint{}.Value()
	require.NoError(t, err)
	assert.Equal(t, "0", value)
}

func TestUint_decoders(t *testing.T) {
	t.Parallel()

	var fromJSON struct {
		A bigint.Uint `json:"a"`
		B bigint.Uint `json:"b"`
	}

	require.NoError(t, json.Unmarshal([]byte(`{"a":`+max256+`,"b":null}`), &fromJSON))
	assert.Equal(t, max256, fromJSON.A.String())
	assert.True(t, fromJSON.B.IsZero())

	require.Error(t, json.Unmarshal([]byte(`{"a":-1}`), &fromJSON))
	require.Error(t, json.Unmarshal([]byte(`{"a":"5"}`), &fromJSON))
	require.Error(t, json.Unmarshal([]byte(`{"a":1.5}`), &fromJSON))

	var amount bigint.Uint
	require.NoError(t, amount.UnmarshalText([]byte("+0042")))
	assert.Equal(t, "42", amount.String())
	require.ErrorIs(t, amount.UnmarshalText([]byte("-1")), bigint.ErrNegative)
	assert.Equal(t, "42", amount.String(), "a failed decode leaves the value unchanged")

	for _, tc := range []struct {
		src  any
		want string
	}{{"15", "15"}, {[]byte("16"), "16"}, {int64(17), "17"}, {nil, "0"}, {numeric78, numeric78}} {
		var scanned bigint.Uint

		require.NoError(t, scanned.Scan(tc.src))
		assert.Equal(t, tc.want, scanned.String())
	}

	for _, src := range []any{"x", "-1", fraction, 1.5, true, uint64(1), int64(-1)} {
		var scanned bigint.Uint

		require.Error(t, scanned.Scan(src), "%#v", src)
	}
}

func TestUint_arithmeticAndCompare(t *testing.T) {
	t.Parallel()

	left, right := mustUint(t, overUint64), bigint.FromUint64(5)

	assert.Equal(t, "18446744073709551621", left.Add(right).String())
	assert.Equal(t, "18446744073709551611", left.Sub(right).String())
	assert.Equal(t, "-18446744073709551611", right.Sub(left).String())
	assert.Equal(t, 1, left.Cmp(right))
	assert.Equal(t, -1, right.Cmp(left))
	assert.Equal(t, 0, left.Cmp(mustUint(t, overUint64)))
	assert.True(t, left.Equal(mustUint(t, "+"+overUint64)))
	assert.Equal(t, 65, left.BitLen())
	assert.Equal(t, 1, left.Sign())

	_, ok := left.Uint64()
	assert.False(t, ok)

	n, ok := bigint.FromUint64(math.MaxUint64).Uint64()
	assert.True(t, ok)
	assert.Equal(t, uint64(math.MaxUint64), n)
	assert.Equal(t, "5", right.Int().String())
}

func TestUint_humanizeEqualsReference(t *testing.T) {
	t.Parallel()

	values := []string{
		"0",
		"1",
		"5",
		"9",
		"10",
		"100",
		"12345",
		"100000",
		"123456789",
		"1000000000000000000",
		"1500000000000000000",
		max256,
	}

	for _, input := range values {
		ref, _ := new(big.Int).SetString(input, 10)

		for decimals := range 20 {
			assert.Equal(
				t,
				referenceHumanize(ref, decimals),
				mustUint(t, input).Humanize(uint(decimals)),
				"%s/%d",
				input,
				decimals,
			)
		}

		assert.Equal(t, referenceHumanize(ref, 78), mustUint(t, input).Humanize(78), "%s/78", input)
	}

	assert.Equal(t, fraction, mustUint(t, "1500000000000000000").Humanize(18))
	assert.Equal(t, "0.000001", bigint.FromUint64(1).Humanize(6))
	assert.Equal(t, "1", mustUint(t, "1000000").Humanize(6))
}

func TestNullUint_holdsAValidZero(t *testing.T) {
	t.Parallel()

	var unset null.Null[bigint.Uint]

	assert.False(t, unset.Valid)
	assert.Equal(t, "0", unset.Val.String())

	set := null.From(mustUint(t, "7"))
	got, ok := set.Get()
	assert.True(t, ok)
	assert.Equal(t, "7", got.String())

	zero := null.From(bigint.Uint{})
	assert.True(t, zero.Valid)
	assert.True(t, zero.Val.IsZero())
	assert.Equal(t, "0", zero.Or(bigint.FromUint64(1)).String())
	assert.Equal(t, "1", unset.Or(bigint.FromUint64(1)).String())

	p := set.Ptr()
	require.NotNil(t, p)
	assert.Equal(t, "7", p.String())
}
