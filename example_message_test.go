//go:build !functional && !integration

package ocpp201j_test

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp201j"
)

// NewCall builds the HeartbeatRequest of a Charging Station. A
// HeartbeatRequest without customData has no fields, so its Payload is the
// empty object, which section 4.1.5 calls good practice.
func ExampleNewCall() {
	messageId, err := ocpp201j.NewMessageId("19223201")
	if err != nil {
		fmt.Println(err)

		return
	}

	call, err := ocpp201j.NewCall(
		messageId, ocpp201j.ActionHeartbeat, json.RawMessage(`{}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	data, err := json.Marshal(call)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(data))

	// Output:
	// [2,"19223201","Heartbeat",{}]
}

// NewCallResult answers the Call with the same MessageId.
func ExampleNewCallResult() {
	messageId, err := ocpp201j.NewMessageId("19223201")
	if err != nil {
		fmt.Println(err)

		return
	}

	payload := json.RawMessage(`{"currentTime":"2013-02-01T20:53:32.486Z"}`)

	callResult, err := ocpp201j.NewCallResult(messageId, payload)
	if err != nil {
		fmt.Println(err)

		return
	}

	data, err := json.Marshal(callResult)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(data))

	// Output:
	// [3,"19223201",{"currentTime":"2013-02-01T20:53:32.486Z"}]
}

// NewCallError builds the CALLERROR example of section 4.2.3. With no error
// details, ErrorDetails MUST be the empty object.
func ExampleNewCallError() {
	messageId, err := ocpp201j.NewMessageId("162376037")
	if err != nil {
		fmt.Println(err)

		return
	}

	callError, err := ocpp201j.NewCallError(
		messageId,
		ocpp201j.ErrorCodeNotSupported,
		"SetDisplayMessageRequest not supported",
		json.RawMessage(`{}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	data, err := json.Marshal(callError)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(data))

	// Output:
	// [4,"162376037","NotSupported","SetDisplayMessageRequest not supported",{}]
}

// A message ID has at most 36 characters, "to allow for UUIDs/GUIDs"
// (Table 4).
func ExampleNewMessageId() {
	const uuid = "550e8400-e29b-41d4-a716-446655440000"

	messageId, err := ocpp201j.NewMessageId(uuid)
	fmt.Println(messageId, err)

	_, err = ocpp201j.NewMessageId(uuid + "-1")
	fmt.Println(err)

	// Output:
	// 550e8400-e29b-41d4-a716-446655440000 <nil>
	// MessageId: invalid OCPP-J message (38 bytes): unique message ID, maximum length of 36 characters, to allow for UUIDs/GUIDs (OCPP 2.0.1 Part 4 section 4.1.4)
}

// ParseErrorCode accepts only the values of Table 8, with the spec spelling.
// The match is case-sensitive.
func ExampleParseErrorCode() {
	code, err := ocpp201j.ParseErrorCode("OccurrenceConstraintViolation")
	fmt.Println(code, err)

	_, err = ocpp201j.ParseErrorCode("occurrenceConstraintViolation")
	fmt.Println(err != nil)

	// Output:
	// OccurrenceConstraintViolation <nil>
	// true
}
