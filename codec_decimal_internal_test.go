//go:build !functional && !integration

package ocpp201j

import "testing"

// plainDecimal is a decimal in decimal notation, which the functions keep.
const plainDecimal = "16.5"

func TestDecimalNotation(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ number, want string }{
		{plainDecimal, plainDecimal},
		{"1.5e1", "15"},
		{"1.25E1", "12.5"},
		{"5e-3", "0.005"},
		{"-2.5e-1", "-0.25"},
		{"3e+2", "300"},
		{"1e101", "1e101"},
		{"1e-101", "1e-101"},
		{"0e500", "0"},
		{"-0.0E-500", "0"},
		{"1e500", "1e500"},
		{"1ex", "1ex"},
	} {
		if got := decimalNotation(test.number); got != test.want {
			t.Fatalf("%s: got %q, want %q", test.number, got, test.want)
		}
	}
}

func TestOptionalDecimal_absent(t *testing.T) {
	t.Parallel()

	if number := optionalDecimal(nil); number != nil {
		t.Fatalf("got %v, want nil", *number)
	}
}
