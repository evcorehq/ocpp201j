//go:build !functional && !integration

package ocpp201j_test

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/bootnotification"
	types "github.com/evcorehq/ocpp201types"
)

// Example answers a message as a CSMS does. It reads the CALL of a
// Charging Station, decodes its Payload into a checked message, builds the
// answer and writes the CALLRESULT that goes back.
//
//nolint:cyclop,revive // pkg.go.dev shows only this function, so it has every step.
func Example() {
	frame := []byte(`[2, "19223201", "BootNotification",` +
		` {"reason": "PowerUp", "chargingStation":` +
		` {"model": "SingleSocketCharger", "vendorName": "VendorX"}}]`)

	message, err := ocpp201j.Parse(frame)
	if err != nil {
		fmt.Println(err)

		return
	}

	call, isCall := message.(ocpp201j.Call)
	if !isCall || call.Action() != ocpp201j.ActionBootNotification {
		return
	}

	request, err := ocpp201j.DecodeRequest[bootnotification.Request](
		call.Payload(),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(call.Action(), "from a", request.ChargingStation().Model())

	currentTime, err := types.NewDateTime("2026-12-28T10:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	const heartbeatSeconds = 300

	interval, err := types.NewInteger(heartbeatSeconds)
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := bootnotification.NewResponse(
		bootnotification.ResponseFields{
			CurrentTime: currentTime,
			Interval:    interval,
			Status:      types.RegistrationStatusEnumTypeAccepted,
			StatusInfo:  nil,
			CustomData:  nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	payload, err := ocpp201j.EncodeResponse(response)
	if err != nil {
		fmt.Println(err)

		return
	}

	result, err := ocpp201j.NewCallResult(call.MessageId(), payload)
	if err != nil {
		fmt.Println(err)

		return
	}

	answer, err := json.Marshal(result)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(answer))
	// Output:
	// BootNotification from a SingleSocketCharger
	// [3,"19223201",{"currentTime":"2026-12-28T10:00:00Z","interval":300,"status":"Accepted"}]
}
