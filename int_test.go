package bigint_test

import (
	"bytes"
	"encoding/json"
	"math"
	"math/big"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gokern/bigint"
)

func TestInt_zeroValueIsZero(t *testing.T) {
	t.Parallel()

	var delta bigint.Int

	assert.Equal(t, "0", delta.String())
	assert.True(t, delta.IsZero())
	assert.Zero(t, delta.Sign())
	assert.Zero(t, delta.BitLen())
	assert.Equal(t, "0", delta.Neg().String())
	assert.True(t, delta.Equal(bigint.FromBig(nil)))
	assert.True(t, delta.Equal(mustInt(t, "-0")))

	n, ok := delta.Int64()
	assert.True(t, ok)
	assert.Zero(t, n)
}

func TestInt_copiesAtTheBoundary(t *testing.T) {
	t.Parallel()

	input := big.NewInt(-42)
	delta := bigint.FromBig(input)

	input.SetInt64(7)
	assert.Equal(t, "-42", delta.String(), "constructor must copy its input")

	out := delta.Big()
	out.SetInt64(9)
	assert.Equal(t, "-42", delta.String(), "Big must return left copy")

	neg := delta.Neg()
	assert.Equal(t, "42", neg.String())
	assert.Equal(t, "-42", delta.String(), "Neg must not change its receiver")
}

func TestParseInt_acceptsEverySpellingOfBase10SetString(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"", "0", "007", "+5", "-0", "-5", "-007", "--1", "+-1", " 1", "1_000",
		"0x10", "1e3", fraction, "-" + numeric78, numeric78, "-" + max256,
	}

	for _, input := range inputs {
		want, ok := new(big.Int).SetString(input, 10)

		got, err := bigint.ParseInt(input)
		if !ok {
			require.ErrorIs(t, err, bigint.ErrInvalid, "%q", input)

			continue
		}

		require.NoError(t, err, "%q", input)
		assert.Equal(t, want.String(), got.String(), "%q", input)
	}
}

func TestInt_encodingsEqualBigInt(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"0", "1", "-1", "-9223372036854775809", "9223372036854775808",
		"-" + numeric78, numeric78, "-" + max256,
	}

	for _, input := range inputs {
		ref, _ := new(big.Int).SetString(input, 10)
		delta := mustInt(t, input)

		refText, err := ref.MarshalText()
		require.NoError(t, err)
		refJSON, err := json.Marshal(ref)
		require.NoError(t, err)

		text, err := delta.MarshalText()
		require.NoError(t, err)
		encoded, err := json.Marshal(delta)
		require.NoError(t, err)
		value, err := delta.Value()
		require.NoError(t, err)

		assert.Equal(t, ref.String(), delta.String())
		assert.Equal(t, refText, text)
		assert.True(t, bytes.Equal(refJSON, encoded), "got %s, want %s", encoded, refJSON)
		assert.Equal(t, input, value, "the SQL form is the decimal string left numeric(78,0) takes")
	}
}

func TestInt_encodingGoldens(t *testing.T) {
	t.Parallel()

	encoded, err := json.Marshal(struct {
		Delta bigint.Int `json:"delta"`
		Zero  bigint.Int `json:"zero"`
		Omit  bigint.Int `json:"omit,omitzero"`
	}{Delta: mustInt(t, "-9223372036854775809")})
	require.NoError(t, err)
	assert.Equal(t, `{"delta":-9223372036854775809,"zero":0}`, string(encoded))

	value, err := mustInt(t, "-1").Value()
	require.NoError(t, err)
	assert.Equal(t, "-1", value)

	value, err = bigint.Int{}.Value()
	require.NoError(t, err)
	assert.Equal(t, "0", value)
}

func TestInt_decoders(t *testing.T) {
	t.Parallel()

	var fromJSON struct {
		A bigint.Int `json:"a"`
		B bigint.Int `json:"b"`
	}

	require.NoError(t, json.Unmarshal([]byte(`{"a":-`+max256+`,"b":null}`), &fromJSON))
	assert.Equal(t, "-"+max256, fromJSON.A.String())
	assert.True(t, fromJSON.B.IsZero())
	require.Error(t, json.Unmarshal([]byte(`{"a":"5"}`), &fromJSON))

	for _, tc := range []struct {
		src  any
		want string
	}{{"-15", "-15"}, {[]byte("16"), "16"}, {int64(-17), "-17"}, {nil, "0"}} {
		var scanned bigint.Int

		require.NoError(t, scanned.Scan(tc.src))
		assert.Equal(t, tc.want, scanned.String())
	}

	for _, src := range []any{"x", fraction, 1.5, true, uint64(1)} {
		var scanned bigint.Int

		require.ErrorIs(t, scanned.Scan(src), bigint.ErrInvalid, "%#v", src)
	}
}

func TestInt_arithmeticAndConversion(t *testing.T) {
	t.Parallel()

	left, right := bigint.FromInt64(math.MinInt64), bigint.FromInt64(-1)

	assert.Equal(t, "-9223372036854775809", left.Add(right).String())
	assert.Equal(t, "-9223372036854775807", left.Sub(right).String())
	assert.Equal(t, "9223372036854775808", left.Neg().String())
	assert.Equal(t, -1, left.Cmp(right))
	assert.Equal(t, 64, left.BitLen())
	assert.Equal(t, -1, left.Sign())

	n, ok := left.Int64()
	assert.True(t, ok)
	assert.Equal(t, int64(math.MinInt64), n)

	_, ok = left.Add(right).Int64()
	assert.False(t, ok)

	_, err := left.Uint()
	require.ErrorIs(t, err, bigint.ErrNegative)

	u, err := left.Neg().Uint()
	require.NoError(t, err)
	assert.Equal(t, "9223372036854775808", u.String())

	delta := mustUint(t, "3").Sub(mustUint(t, "10"))
	assert.Equal(t, "-7", delta.String())
}

func TestZero_hasOneInternalForm(t *testing.T) {
	t.Parallel()

	zeroU, zeroI := bigint.Uint{}, bigint.Int{}
	one, minusOne := bigint.FromUint64(1), bigint.FromInt64(-1)

	fromNew, err := bigint.NewUint(new(big.Int))
	require.NoError(t, err)

	fromSub, err := one.Sub(one).Uint()
	require.NoError(t, err)

	fromInt, err := zeroI.Uint()
	require.NoError(t, err)

	var scanned, unmarshaled bigint.Uint

	require.NoError(t, scanned.Scan("0"))
	require.NoError(t, unmarshaled.UnmarshalText([]byte("+0")))

	for name, got := range map[string]bigint.Uint{
		"parse":       mustUint(t, "0"),
		"parse -0":    mustUint(t, "-000"),
		"new":         fromNew,
		"from":        bigint.FromUint64(0),
		"sub":         fromSub,
		"scan":        scanned,
		"unmarshal":   unmarshaled,
		"int to uint": fromInt,
	} {
		assert.True(t, reflect.DeepEqual(zeroU, got), name)
	}

	for name, got := range map[string]bigint.Int{
		"parse":    mustInt(t, "-0"),
		"from big": bigint.FromBig(new(big.Int)),
		"from":     bigint.FromInt64(0),
		"add":      minusOne.Add(one.Int()),
		"sub":      minusOne.Sub(minusOne),
		"neg":      zeroI.Neg(),
		"uint sub": one.Sub(one),
		"uint add": zeroU.Int().Add(zeroU.Int()),
		"uint int": zeroU.Int(),
	} {
		assert.True(t, reflect.DeepEqual(zeroI, got), name)
	}

	assert.True(t, reflect.DeepEqual(zeroU, zeroU.Add(zeroU)))
}

func TestMulAndBytes(t *testing.T) {
	t.Parallel()

	big1 := mustUint(t, overUint64)
	assert.Equal(t, "340282366920938463463374607431768211456", big1.Mul(big1).String())
	assert.True(t, reflect.DeepEqual(bigint.Uint{}, big1.Mul(bigint.Uint{})))
	assert.True(t, reflect.DeepEqual(bigint.Uint{}, bigint.Uint{}.Mul(big1)))

	neg := bigint.FromInt64(-3)
	assert.Equal(t, "-21", neg.Mul(bigint.FromInt64(7)).String())
	assert.Equal(t, "9", neg.Mul(neg).String())
	assert.True(t, reflect.DeepEqual(bigint.Int{}, neg.Mul(bigint.Int{})))
	assert.Equal(t, "-3", neg.String(), "Mul must not change its receiver")

	assert.Equal(t, "256", bigint.UintFromBytes([]byte{1, 0}).String())
	assert.Equal(t, "256", bigint.UintFromBytes([]byte{0, 0, 1, 0}).String())
	assert.Equal(
		t,
		"18446744073709551616",
		bigint.UintFromBytes([]byte{1, 0, 0, 0, 0, 0, 0, 0, 0}).String(),
	)

	for _, in := range [][]byte{nil, {}, {0}, {0, 0, 0}} {
		assert.True(t, reflect.DeepEqual(bigint.Uint{}, bigint.UintFromBytes(in)), "%v", in)
	}

	raw := []byte{0xff}
	got := bigint.UintFromBytes(raw)
	raw[0] = 0

	assert.Equal(t, "255", got.String(), "the input bytes are not retained")
}
