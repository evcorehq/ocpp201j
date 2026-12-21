//go:build !functional && !integration

package ocpp201j_test

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/bootnotification"
	"github.com/evcorehq/ocpp201messages/heartbeat"
	types "github.com/evcorehq/ocpp201types"
)

// DecodeRequest reads the Payload of the BootNotification example of
// section 4.2.1 into a bootnotification.Request.
func ExampleDecodeRequest() {
	payload := json.RawMessage(`{"reason": "PowerUp", "chargingStation":` +
		` {"model": "SingleSocketCharger", "vendorName": "VendorX"}}`)

	request, err := ocpp201j.DecodeRequest[bootnotification.Request](payload)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(request.Reason())
	fmt.Println(request.ChargingStation().Model())

	// Output:
	// PowerUp
	// SingleSocketCharger
}

// Each fault is a *PayloadError that names the ErrorCode of Table 8 to send
// in a CallError.
func ExampleDecodeRequest_errors() {
	payload := json.RawMessage(`{"reason": "PowerUp", "color": "red"}`)

	_, err := ocpp201j.DecodeRequest[bootnotification.Request](payload)

	payloadErr, isPayload := errors.AsType[*ocpp201j.PayloadError](err)
	if isPayload {
		fmt.Println(payloadErr.Field, payloadErr.ErrorCode)
	}

	fmt.Println(err)

	// Output:
	// chargingStation OccurrenceConstraintViolation
	// chargingStation: invalid OCPP-J payload (OccurrenceConstraintViolation): required (OCPP 2.0.1 Part 2 Messages 1.2.1)
	// color: invalid OCPP-J payload (ProtocolError, 5 bytes): in the JSON schema files all classes have the attribute additionalProperties set to false, such that a JSON parser will not accept any other properties in the message (OCPP 2.0.1 Part 4 section 9)
}

// EncodeResponse writes a HeartbeatResponse as the Payload of a
// CallResult.
func ExampleEncodeResponse() {
	currentTime, err := types.NewDateTime("2026-12-20T10:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	response := heartbeat.NewResponse(heartbeat.ResponseFields{
		CurrentTime: currentTime,
		CustomData:  nil,
	})

	payload, err := ocpp201j.EncodeResponse(response)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(payload))

	// Output:
	// {"currentTime":"2026-12-20T10:00:00Z"}
}
