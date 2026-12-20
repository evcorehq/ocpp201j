//go:build !functional && !integration

package ocpp201j_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp201j"
)

// Parse reads the BootNotification example of section 4.2.1. A type switch
// finds the kind of message.
func ExampleParse() {
	data := []byte(`[2, "19223201", "BootNotification",` +
		` {"reason": "PowerUp", "chargingStation":` +
		` {"model": "SingleSocketCharger", "vendorName": "VendorX"}}]`)

	message, err := ocpp201j.Parse(data)
	if err != nil {
		fmt.Println(err)

		return
	}

	switch message := message.(type) {
	case ocpp201j.Call:
		fmt.Println("Call", message.MessageId(), message.Action())
		fmt.Println(string(message.Payload()))
	case ocpp201j.CallResult:
		fmt.Println("CallResult", message.MessageId())
	case ocpp201j.CallError:
		fmt.Println("CallError", message.MessageId(), message.ErrorCode())
	default:
		fmt.Println("no other message type exists")
	}

	// Output:
	// Call 19223201 BootNotification
	// {"reason": "PowerUp", "chargingStation": {"model": "SingleSocketCharger", "vendorName": "VendorX"}}
}

// A CallResult does not carry the Action: the receiver finds it from the Call
// with the same MessageId (section 4.1.6).
func ExampleParse_callResult() {
	data := []byte(`[3, "19223201", {"currentTime": "2013-02-01T20:53:32.486Z",
		"interval": 300, "status": "Accepted"}]`)

	message, err := ocpp201j.Parse(data)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(message.MessageType(), message.MessageId())

	// Output:
	// CALLRESULT 19223201
}

// The CALLERROR example of section 4.2.3.
func ExampleParse_callError() {
	data := []byte(`[4, "162376037", "NotSupported",
		"SetDisplayMessageRequest not supported", {}]`)

	message, err := ocpp201j.Parse(data)
	if err != nil {
		fmt.Println(err)

		return
	}

	callError, isCallError := message.(ocpp201j.CallError)
	if !isCallError {
		return
	}

	fmt.Println(callError.ErrorCode())
	fmt.Println(callError.ErrorDescription())
	fmt.Println(string(callError.ErrorDetails()))

	// Output:
	// NotSupported
	// SetDisplayMessageRequest not supported
	// {}
}

// Section 4.1.3, as errata 2026-09 item 4.1 corrects it: "When a system
// receives a message with a Message Type Number not in this list, it SHALL
// ignore the message." Parse reports it with ErrUnsupportedMessageType, so
// the application can ignore the message.
func ExampleParse_unsupportedMessageType() {
	_, err := ocpp201j.Parse([]byte(`[5, "19223201", {}]`))

	fmt.Println(errors.Is(err, ocpp201j.ErrUnsupportedMessageType))
	fmt.Println(err)

	// Output:
	// true
	// MessageTypeId: unsupported OCPP-J message type (1 byte): when a system receives a message with a Message Type Number not in this list, it SHALL ignore the message (OCPP 2.0.1 Part 4 section 4.1.3)
}

// Table 8 answers an unknown Action with NotImplemented. Parse keeps the
// Action, and Action.IsValid tells whether it is the Action of one of the 64
// messages of OCPP 2.0.1.
func ExampleParse_unknownAction() {
	message, err := ocpp201j.Parse([]byte(`[2, "42", "Unknown", {}]`))
	if err != nil {
		fmt.Println(err)

		return
	}

	call, isCall := message.(ocpp201j.Call)
	if !isCall {
		return
	}

	fmt.Println(call.Action(), call.Action().IsValid())

	// Output:
	// Unknown false
}

// Every element that breaks a rule is reported as a *ValidationError, with
// the element, the spec text of the rule and its section.
func ExampleValidationError() {
	_, err := ocpp201j.Parse([]byte(`[4, "1", "FormationViolation", "", {}]`))

	validationErr, found := errors.AsType[*ocpp201j.ValidationError](err)
	if !found {
		return
	}

	fmt.Println(validationErr.Field)
	fmt.Println(validationErr.Rule)
	fmt.Println(validationErr.Section)

	// Output:
	// ErrorCode
	// This field MUST contain a string from the RPC Framework Error Codes table.
	// 4.2.3
}
