//go:build !functional && !integration

package ocpp201j_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

const (
	// firstFault and secondFault are indexes in a list of faults.
	firstFault  = 0
	secondFault = 1
	// oneFault is the length of a list with one fault.
	oneFault = 1
	// errFmtRule and errFmtSection report a wrong Rule or Section.
	errFmtRule    = "got rule %q"
	errFmtSection = "got section %q"
)

// payloadErrors returns every *PayloadError in err, the joined error of a
// decode or encode function, or fails the test.
func payloadErrors(t *testing.T, err error) []*ocpp201j.PayloadError {
	t.Helper()

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined {
		t.Fatalf("expected joined errors, got %v", err)
	}

	causes := joined.Unwrap()
	result := make([]*ocpp201j.PayloadError, len(causes))

	for index, cause := range causes {
		payloadErr, isPayload := errors.AsType[*ocpp201j.PayloadError](cause)
		if !isPayload {
			t.Fatalf("expected a *PayloadError, got %T: %v", cause, cause)
		}

		result[index] = payloadErr
	}

	return result
}

// payloadFault returns the only *PayloadError in err, or fails the test
// unless it is for field, with code, and wraps ErrInvalidMessage.
func payloadFault(
	t *testing.T,
	err error,
	field string,
	code ocpp201j.ErrorCode,
) *ocpp201j.PayloadError {
	t.Helper()

	faults := payloadErrors(t, err)
	if len(faults) != oneFault {
		t.Fatalf("expected one *PayloadError, got %d: %v", len(faults), err)
	}

	if !errors.Is(err, ocpp201j.ErrInvalidMessage) {
		t.Fatalf("expected ErrInvalidMessage, got %v", err)
	}

	fault := faults[firstFault]
	if fault.Field != field || fault.ErrorCode != code {
		t.Fatalf(
			"got field %q code %s, want %q %s",
			fault.Field, fault.ErrorCode, field, code,
		)
	}

	return fault
}

// checkFault fails the test unless err holds one *PayloadError for field,
// with code.
func checkFault(
	t *testing.T,
	err error,
	field string,
	code ocpp201j.ErrorCode,
) {
	t.Helper()

	_ = payloadFault(t, err, field, code)
}

// requireFault fails the test unless err holds one *PayloadError for
// field, with code, rule and section.
func requireFault(
	t *testing.T,
	err error,
	field string,
	code ocpp201j.ErrorCode,
	rule, section string,
) {
	t.Helper()

	fault := payloadFault(t, err, field, code)
	if fault.Rule != rule {
		t.Fatalf(errFmtRule, fault.Rule)
	}

	if fault.Section != section {
		t.Fatalf(errFmtSection, fault.Section)
	}
}

// requestErr returns the error of DecodeRequest[P](payload), or fails the
// test if there is none.
func requestErr[P ocpp201j.RequestPayload](t *testing.T, payload string) error {
	t.Helper()

	value, err := ocpp201j.DecodeRequest[P](json.RawMessage(payload))
	if err == nil {
		t.Fatalf("expected an error, got %#v", value)
	}

	return err
}

// responseErr returns the error of DecodeResponse[P](payload), or fails
// the test if there is none.
func responseErr[P ocpp201j.ResponsePayload](
	t *testing.T,
	payload string,
) error {
	t.Helper()

	value, err := ocpp201j.DecodeResponse[P](json.RawMessage(payload))
	if err == nil {
		t.Fatalf("expected an error, got %#v", value)
	}

	return err
}
