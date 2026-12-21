//go:build !functional && !integration

package ocpp201j

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"testing"

	types "github.com/evcorehq/ocpp201types"
)

func TestDecodeTarget_notPayload(t *testing.T) {
	t.Parallel()

	// The constraints let no other type reach decodeTarget.
	var number int

	err := decodeTarget(&number, json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestEncodeValue_notPayload(t *testing.T) {
	t.Parallel()

	// The constraints let no other type reach encodeValue.
	const notPayload = 1

	data, err := encodeValue(notPayload)
	if data != nil || err != nil {
		t.Fatalf("got %s, %v, want nil, nil", data, err)
	}
}

func TestMarshalPayload_invalid(t *testing.T) {
	t.Parallel()

	// The JSON forms of the messages always marshal; a channel does not.
	_, err := marshalPayload(make(chan int))
	if !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("got %v, want ErrInvalidMessage", err)
	}
}

func TestCheckBuild_nil(t *testing.T) {
	t.Parallel()

	err := checkBuild("Messages 1.1.1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestJoinPath(t *testing.T) {
	t.Parallel()

	const (
		evseId = "evseId"
		status = "status"
	)

	for _, test := range []struct{ path, field, want string }{
		{evseId, "", evseId},
		{"", status, status},
		{evseId, "[0]", "evseId[0]"},
		{"idTokenInfo", status, "idTokenInfo.status"},
	} {
		if got := joinPath(test.path, test.field); got != test.want {
			t.Fatalf("got %q, want %q", got, test.want)
		}
	}
}

func TestMaxItems(t *testing.T) {
	t.Parallel()

	const (
		four     = 4
		thousand = 1024
	)

	for _, test := range []struct {
		card string
		want int
	}{
		{"0..4", four},
		{"1..1024", thousand},
		{"1..*", noMaximum},
		{"0..*", noMaximum},
	} {
		if got := maxItems(test.card); got != test.want {
			t.Fatalf("%s: got %d, want %d", test.card, got, test.want)
		}
	}
}

func TestIntegerRule(t *testing.T) {
	t.Parallel()

	if strconv.IntSize == integerBits {
		t.Skip("types.NewInteger rejects no int on a 32-bit platform")
	}

	tooLarge := math.MaxInt32
	tooLarge++

	_, err := types.NewInteger(tooLarge)

	cause, isTypes := errors.AsType[*types.ValidationError](err)
	if !isTypes || cause.Rule != integerRule ||
		cause.Section != integerSection {
		t.Fatalf("integerRule differs from ocpp201types: %v", err)
	}
}
