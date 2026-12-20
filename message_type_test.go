//go:build !functional && !integration

package ocpp201j_test

import (
	"testing"

	"github.com/evcorehq/ocpp201j"
)

const (
	// Message Type Numbers of Table 3.
	callNumber       = 2
	callResultNumber = 3
	callErrorNumber  = 4
	// unknownNumber is not a Message Type Number.
	unknownNumber = 5
)

func TestMessageType_numbers(t *testing.T) {
	t.Parallel()

	if ocpp201j.MessageTypeCall != callNumber ||
		ocpp201j.MessageTypeCallResult != callResultNumber ||
		ocpp201j.MessageTypeCallError != callErrorNumber {
		t.Fatal("MessageType values must be 2, 3 and 4 (Table 3)")
	}
}

func TestMessageType_IsValid(t *testing.T) {
	t.Parallel()

	for _, messageType := range []ocpp201j.MessageType{
		ocpp201j.MessageTypeCall,
		ocpp201j.MessageTypeCallResult,
		ocpp201j.MessageTypeCallError,
	} {
		if !messageType.IsValid() {
			t.Errorf("%v: IsValid() = false", messageType)
		}
	}
}

func TestMessageType_IsValid_unknown(t *testing.T) {
	t.Parallel()

	if ocpp201j.MessageType(unknownNumber).IsValid() {
		t.Fatal("5 must not be valid")
	}
}

func TestMessageType_String(t *testing.T) {
	t.Parallel()

	want := map[ocpp201j.MessageType]string{
		ocpp201j.MessageTypeCall:            "CALL",
		ocpp201j.MessageTypeCallResult:      "CALLRESULT",
		ocpp201j.MessageTypeCallError:       "CALLERROR",
		ocpp201j.MessageType(unknownNumber): "MessageType(5)",
	}

	for messageType, text := range want {
		if messageType.String() != text {
			t.Errorf(errFmtGotWantQ, messageType.String(), text)
		}
	}
}
