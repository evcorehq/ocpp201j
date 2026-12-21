//go:build !functional && !integration

package ocpp201j_test

import (
	"errors"
	"fmt"
	"net/url"
	"path"

	"github.com/evcorehq/ocpp201j"
)

// WebSocketSubprotocol is the value of the Sec-WebSocket-Protocol header
// that a Charging Station sends to ask for OCPP 2.0.1 (Part 4, section
// 3.1.3).
func ExampleWebSocketSubprotocol() {
	fmt.Println("Sec-WebSocket-Protocol: " + ocpp201j.WebSocketSubprotocol)

	// Output:
	// Sec-WebSocket-Protocol: ocpp2.0.1
}

// The variables of Part 4, section 8 belong to the component OCPPCommCtrlr.
// A CSMS sets them with SetVariables, as any other variable.
func ExampleKeyWebSocketPingInterval() {
	fmt.Printf(
		`{"component":{"name":%q},"variable":{"name":%q},`+
			`"attributeValue":"60"}`+"\n",
		ocpp201j.ComponentOCPPCommCtrlr,
		ocpp201j.KeyWebSocketPingInterval,
	)

	// Output:
	// {"component":{"name":"OCPPCommCtrlr"},"variable":{"name":"WebSocketPingInterval"},"attributeValue":"60"}
}

// The connection URL ends with the percent-encoded Charging Station
// identity (section 3.1.1, example 2). Decode the last segment of the path,
// then build the identity.
func ExampleNewChargingStationIdentity() {
	connectionURL, err := url.Parse("wss://csms.example.com/ocppj/RDAM%7C123")
	if err != nil {
		fmt.Println(err)

		return
	}

	identity, err := ocpp201j.NewChargingStationIdentity(
		path.Base(connectionURL.Path),
	)
	fmt.Println(identity, err)

	_, err = ocpp201j.NewChargingStationIdentity("RDAM:123")
	fmt.Println(errors.Is(err, ocpp201j.ErrInvalidChargingStationIdentity))

	// Output:
	// RDAM|123 <nil>
	// true
}

// identifierString is case-insensitive, so Equal ignores case.
func ExampleChargingStationIdentity_Equal() {
	first, _ := ocpp201j.NewChargingStationIdentity("CS001")
	second, _ := ocpp201j.NewChargingStationIdentity("cs001")

	fmt.Println(first == second, first.Equal(second))

	// Output:
	// false true
}
