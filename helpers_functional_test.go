//go:build !unit && !integration

package ocpp201j_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

// Helpers of the functional tests. The unit tests declare the same
// helpers without the fn prefix: a helper is declared once per level.

const (
	// fnSampleId is the MessageId of the BootNotification example of 4.2.1.
	fnSampleId = "19223201"
	// fnEmptyObject is the Payload or ErrorDetails with no content.
	fnEmptyObject = `{}`
	// fnBootPayload is the Payload of the example of section 4.2.1.
	fnBootPayload = `{"reason":"PowerUp","chargingStation":` +
		`{"model":"SingleSocketCharger","vendorName":"VendorX"}}`
	// fnErrFmtUnexpected is the message for an unexpected error.
	fnErrFmtUnexpected = "unexpected error: %v"
	// fnErrFmtGotWant is the message for a value that differs.
	fnErrFmtGotWant = "got %v, want %v"
	// fnErrFmtGotWantQ is the message for a text that differs.
	fnErrFmtGotWantQ = "got %q, want %q"
	// fnErrNoError is the message for a missing error.
	fnErrNoError = "expected an error, got nil"
	// fnFieldAction is the Field of a *ValidationError about the Action.
	fnFieldAction = "Action"
	// fnJSONNull is the JSON literal null.
	fnJSONNull = "null"
	// fnOneMore is the step from the maximum to a length that is too long.
	fnOneMore = 1
)

// fnMustMessageId returns the MessageId of value or fails the test.
func fnMustMessageId(t *testing.T, value string) ocpp201j.MessageId {
	t.Helper()

	messageId, err := ocpp201j.NewMessageId(value)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return messageId
}

// fnMustMarshal returns message as JSON or fails the test.
func fnMustMarshal(t *testing.T, message any) string {
	t.Helper()

	data, err := json.Marshal(message)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return string(data)
}

// fnValidationError returns the first *ValidationError in err, or fails the
// test.
func fnValidationError(t *testing.T, err error) *ocpp201j.ValidationError {
	t.Helper()

	validationErr, found := errors.AsType[*ocpp201j.ValidationError](err)
	if !found {
		t.Fatalf("expected a *ValidationError, got %v", err)
	}

	return validationErr
}

// fnCheckFieldSection fails the test unless err is a *ValidationError for
// field and section that wraps ErrInvalidMessage.
func fnCheckFieldSection(t *testing.T, err error, field, section string) {
	t.Helper()

	if !errors.Is(err, ocpp201j.ErrInvalidMessage) {
		t.Fatalf("expected ErrInvalidMessage, got %v", err)
	}

	validationErr := fnValidationError(t, err)
	if validationErr.Field != field || validationErr.Section != section {
		t.Fatalf(
			"got field %q section %q, want %q %q",
			validationErr.Field, validationErr.Section, field, section,
		)
	}
}

// fnPayloadErrors returns every *PayloadError in err, the joined error of a
// decode or encode function, or fails the test.
func fnPayloadErrors(t *testing.T, err error) []*ocpp201j.PayloadError {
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
