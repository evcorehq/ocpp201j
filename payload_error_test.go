//go:build !functional && !integration

package ocpp201j_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201j"
	types "github.com/evcorehq/ocpp201types"
)

func TestPayloadError_Error(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		err  *ocpp201j.PayloadError
		want string
	}{
		{
			&ocpp201j.PayloadError{
				Field:     "idTokenInfo.status",
				Value:     `"Nope"`,
				ErrorCode: ocpp201j.ErrorCodePropertyConstraintViolation,
				Rule:      "Required. Current status of the ID Token.",
				Section:   "OCPP 2.0.1 Part 2 Datatypes 2.27",
				Err:       ocpp201j.ErrInvalidMessage,
			},
			"idTokenInfo.status: invalid OCPP-J payload " +
				"(PropertyConstraintViolation, 6 bytes): required. Current " +
				"status " +
				"of the ID Token (OCPP 2.0.1 Part 2 Datatypes 2.27)",
		},
		{
			&ocpp201j.PayloadError{
				Field:     "",
				Value:     "",
				ErrorCode: ocpp201j.ErrorCodeFormatViolation,
				Rule:      "",
				Section:   "",
				Err:       nil,
			},
			"invalid OCPP-J payload (FormatViolation)",
		},
	} {
		if got := test.err.Error(); got != test.want {
			t.Fatalf(errFmtGotWantQ, got, test.want)
		}
	}
}

func TestPayloadError_ErrorLeavesOutValue(t *testing.T) {
	t.Parallel()

	err := &ocpp201j.PayloadError{
		Field:     "certificate",
		Value:     "secret-certificate-text",
		ErrorCode: ocpp201j.ErrorCodePropertyConstraintViolation,
		Rule:      "string[0..5500]",
		Section:   "",
		Err:       nil,
	}

	if strings.Contains(err.Error(), err.Value) {
		t.Fatalf("Error includes the value: %s", err.Error())
	}
}

func TestPayloadError_Unwrap(t *testing.T) {
	t.Parallel()

	cause := &types.ValidationError{
		Field:   "",
		Type:    "String20",
		Value:   "",
		Rule:    "string[0..20]",
		Section: "Generic 2.1.4",
		Err:     types.ErrInvalidValue,
	}

	for _, test := range []struct {
		err       error
		wantTypes bool
	}{
		{nil, false},
		{ocpp201j.ErrInvalidMessage, false},
		{cause, true},
	} {
		err := &ocpp201j.PayloadError{
			Field:     "",
			Value:     "",
			ErrorCode: ocpp201j.ErrorCodePropertyConstraintViolation,
			Rule:      "",
			Section:   "",
			Err:       test.err,
		}

		if !errors.Is(err, ocpp201j.ErrInvalidMessage) {
			t.Fatalf("expected ErrInvalidMessage in %v", err)
		}

		if errors.Is(err, types.ErrInvalidValue) != test.wantTypes {
			t.Fatalf("errors.Is ErrInvalidValue: want %v", test.wantTypes)
		}
	}
}
