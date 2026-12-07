package bigint_test

import (
	"encoding/json"
	"fmt"

	"github.com/gokern/null"

	"github.com/gokern/bigint"
)

func ExampleParseUint() {
	amount, err := bigint.ParseUint("1500000000000000000")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(amount, amount.Humanize(18))

	_, err = bigint.ParseUint("-1")
	fmt.Println(err != nil)
	// Output:
	// 1500000000000000000 1.5
	// true
}

func ExampleUint_Sub() {
	received := bigint.FromUint64(7)
	expected := bigint.FromUint64(10)

	missing := received.Sub(expected)
	fmt.Println(missing, missing.Sign())
	// Output: -3 -1
}

func ExampleUint_MarshalJSON() {
	type Balance struct {
		Amount bigint.Uint `json:"amount"`
	}

	out, err := json.Marshal(Balance{Amount: bigint.FromUint64(250)})
	fmt.Println(string(out), err)

	// The zero value is a valid 0.
	out, err = json.Marshal(Balance{})
	fmt.Println(string(out), err)
	// Output:
	// {"amount":250} <nil>
	// {"amount":0} <nil>
}

func ExampleUint_Mul() {
	price := bigint.FromUint64(250)
	quantity := bigint.FromUint64(4_000_000_000_000)

	fmt.Println(price.Mul(quantity))
	// Output: 1000000000000000
}

func ExampleUintFromBytes() {
	fmt.Println(bigint.UintFromBytes([]byte{0x01, 0x00}), bigint.UintFromBytes(nil))
	// Output: 256 0
}

func Example_nullable() {
	var fee null.Null[bigint.Uint] // unknown

	fmt.Println(fee.Valid, fee.Val)

	fee = null.From(bigint.FromUint64(21000))
	fmt.Println(fee.Valid, fee.Val)
	// Output:
	// false 0
	// true 21000
}
