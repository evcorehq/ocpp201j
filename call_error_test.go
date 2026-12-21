//go:build !functional && !integration

package ocpp201j_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

const (
	// specErrorId is the MessageId of the CALLERROR example of section 4.2.3.
	specErrorId = "162376037"
	// specErrorDescription is the errorDescription of that example.
	specErrorDescription = "SetDisplayMessageRequest not supported"
	// specErrorWire is the CALLERROR example of section 4.2.3, compact.
	specErrorWire = `[4,"162376037","NotSupported",` +
		`"SetDisplayMessageRequest not supported",{}]`
	// twoErrors is the number of errors of a call with two wrong arguments.
	twoErrors = 2
)

// newSpecCallError returns the CALLERROR example of section 4.2.3.
func newSpecCallError(t *testing.T) ocpp201j.CallError {
	t.Helper()

	callError, err := ocpp201j.NewCallError(
		mustMessageId(t, specErrorId),
		ocpp201j.ErrorCodeNotSupported,
		specErrorDescription,
		json.RawMessage(emptyObject),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	return callError
}

func TestNewCallError_accessors(t *testing.T) {
	t.Parallel()

	callError := newSpecCallError(t)

	if callError.MessageType() != ocpp201j.MessageTypeCallError ||
		callError.MessageId().Value() != specErrorId ||
		callError.ErrorCode() != ocpp201j.ErrorCodeNotSupported ||
		callError.ErrorDescription() != specErrorDescription ||
		string(callError.ErrorDetails()) != emptyObject {
		t.Fatalf("unexpected CallError: %+v", callError)
	}
}

func TestNewCallError_marshal(t *testing.T) {
	t.Parallel()

	if got := mustMarshal(t, newSpecCallError(t)); got != specErrorWire {
		t.Fatalf(errFmtGotWantQ, got, specErrorWire)
	}
}

func TestNewCallError_emptyDescription(t *testing.T) {
	t.Parallel()

	// Table 7: "otherwise a clear empty string".
	_, err := ocpp201j.NewCallError(
		mustMessageId(t, specErrorId),
		ocpp201j.ErrorCodeGenericError,
		"",
		json.RawMessage(emptyObject),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}
}

func TestNewCallError_unknownErrorCode(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.NewCallError(
		mustMessageId(t, specErrorId), "MadeUpError", "",
		json.RawMessage(emptyObject),
	)
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestNewCallError_invalidDetails(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.NewCallError(
		mustMessageId(t, specErrorId), ocpp201j.ErrorCodeGenericError, "",
		json.RawMessage(`{`),
	)
	checkFieldSection(t, err, "ErrorDetails", "4.1.2")
}

func TestNewCallError_reportsEveryError(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.NewCallError(
		mustMessageId(t, specErrorId), "MadeUpError", "", json.RawMessage(`{`),
	)

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != twoErrors {
		t.Fatalf("expected two joined errors, got %v", err)
	}

	if !errors.Is(err, ocpp201j.ErrInvalidMessage) {
		t.Fatal("every error must wrap ErrInvalidMessage")
	}
}

func TestCallError_ErrorDetails_returnsCopy(t *testing.T) {
	t.Parallel()

	callError := newSpecCallError(t)
	callError.ErrorDetails()[firstByte] = '['

	if string(callError.ErrorDetails()) != emptyObject {
		t.Fatal("ErrorDetails must return a copy")
	}
}
