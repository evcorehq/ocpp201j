//go:build race

package race

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

const (
	// callWire is a BootNotification Call, as in Part 4 section 4.2.1.
	callWire = `[2,"19223201","BootNotification",` +
		`{"reason":"PowerUp","chargingStation":` +
		`{"model":"SingleSocketCharger","vendorName":"VendorX"}}]`
	// callResultWire is a CallResult with the same MessageId.
	callResultWire = `[3,"19223201",{"currentTime":` +
		`"2013-02-01T20:53:32.486Z","interval":300,"status":"Accepted"}]`
	// callErrorWire is a CallError with the same MessageId.
	callErrorWire = `[4,"19223201","NotSupported",` +
		`"SetDisplayMessageRequest not implemented",{}]`
	// testAction is the Action of the Calls that the tests build.
	testAction = ocpp201j.ActionHeartbeat
	// emptyObject is the Payload and ErrorDetails of the tests.
	emptyObject = `{}`
)

// errMismatch reports a result that differs from the expected one.
var errMismatch = errors.New("result mismatch")

// TestParse_Concurrent parses the three message types from many
// goroutines at the same time, from shared byte slices.
func TestParse_Concurrent(t *testing.T) {
	t.Parallel()

	wires := [][]byte{
		[]byte(callWire), []byte(callResultWire), []byte(callErrorWire),
	}

	runConcurrent(t, func(_ int, iteration int) error {
		wire := wires[iteration%len(wires)]

		_, err := ocpp201j.Parse(wire)
		if err != nil {
			return fmt.Errorf("parse %s: %w", wire, err)
		}

		return nil
	})
}

// TestMarshal_ConcurrentSameMessage marshals one parsed message from
// many goroutines and checks that every result is the same.
func TestMarshal_ConcurrentSameMessage(t *testing.T) {
	t.Parallel()

	message, parseErr := ocpp201j.Parse([]byte(callErrorWire))
	if parseErr != nil {
		t.Fatal(parseErr)
	}

	runConcurrent(t, func(_ int, _ int) error {
		data, err := json.Marshal(message)
		if err != nil {
			return fmt.Errorf("marshal: %w", err)
		}

		if string(data) != callErrorWire {
			return fmt.Errorf("%w: %s", errMismatch, data)
		}

		return nil
	})
}

// TestConstructors_Concurrent builds every message type from many
// goroutines at the same time.
func TestConstructors_Concurrent(t *testing.T) {
	t.Parallel()

	payload := json.RawMessage(emptyObject)

	runConcurrent(t, func(_ int, _ int) error {
		messageId, idErr := ocpp201j.NewMessageId("19223201")
		errorCode, codeErr := ocpp201j.ParseErrorCode("NotSupported")
		_, callErr := ocpp201j.NewCall(messageId, testAction, payload)
		_, resultErr := ocpp201j.NewCallResult(messageId, payload)
		_, errorErr := ocpp201j.NewCallError(
			messageId, errorCode, "", payload,
		)

		return errors.Join(idErr, codeErr, callErr, resultErr, errorErr)
	})
}
