//go:build !functional && !integration

package ocpp201j_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

// tooLongMessageId is one character more than Table 4 allows.
const tooLongMessageId = maxMessageIdLength + oneMore

// parseSeeds returns valid messages of Part 4 plus edge cases and invalid
// inputs for FuzzParse.
func parseSeeds() []string {
	return []string{
		`[2,"19223201","BootNotification",` +
			`{"reason":"PowerUp","chargingStation":` +
			`{"model":"SingleSocketCharger","vendorName":"VendorX"}}]`,
		`[2,"19223201","BootNotification",{}]`,
		`[2,"1","Heartbeat",{}]`,
		`[2,"1","Heartbeat",null]`,
		`[3,"19223201",{"currentTime":"2013-02-01T20:53:32.486Z",` +
			`"interval":300,"status":"Accepted"}]`,
		`[3,"19223201",{}]`,
		`[3,"19223201",null]`,
		`[4,"162376037","NotSupported",` +
			`"SetDisplayMessageRequest not implemented",{}]`,
		`[4,"id","GenericError","desc",{"detail":"value"}]`,
		`[4,"id","MessageTypeNotSupported","",{}]`,
		`[4,"id","RpcFrameworkError","",{}]`,
		`[]`,
		`{}`,
		nullSeed,
		`"string"`,
		`42`,
		jsonTrue,
		``,
		`[5,"id","InternalError","",{}]`,
		`[6,"id","Action",{}]`,
		`[9,"id","Action",{}]`,
		`[2.0,"1","Heartbeat",{}]`,
		`[2]`,
		`[2,""]`,
		`[2,"id","",{}]`,
		`[2,"id"]`,
		`[3]`,
		`[4,"id","BadCode","",{}]`,
		`[4,"id","FormationViolation","",{}]`,
		`[4,"id","GenericError","",42]`,
		`[2,123,"Action",{}]`,
		`[2,"1","Heartbeat",[]]`,
		`[3,"1",[]]`,
		`[4,"1","GenericError","",null]`,
		`[4,"1","GenericError","",[]]`,
		"[2,\"1\",\"Heartbeat\",{\"a\":\"\xff\"}]",
		`[2,"` + strings.Repeat("x", tooLongMessageId) + `","Action",{}]`,
	}
}

// FuzzParse feeds random bytes to Parse and verifies:
//   - it never panics;
//   - every error wraps ErrInvalidMessage or ErrUnsupportedMessageType;
//   - a valid message marshals, the result parses again, and marshaling
//     it again gives the same bytes.
func FuzzParse(f *testing.F) {
	for _, seed := range parseSeeds() {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		message, parseErr := ocpp201j.Parse(data)
		if parseErr != nil {
			checkParseFault(t, data, parseErr)

			return
		}

		wireBytes, marshalErr := json.Marshal(message)
		if marshalErr != nil {
			t.Fatalf("marshal failed: %v", marshalErr)
		}

		reparsed, reparseErr := ocpp201j.Parse(wireBytes)
		if reparseErr != nil {
			t.Fatalf(
				"round-trip parse failed: %v\noriginal: %s\n"+
					"marshaled: %s",
				reparseErr, data, wireBytes,
			)
		}

		checkSameWire(t, reparsed, wireBytes)
	})
}

// checkParseFault fails t when err wraps neither ErrInvalidMessage nor
// ErrUnsupportedMessageType.
func checkParseFault(t *testing.T, data []byte, err error) {
	t.Helper()

	if !errors.Is(err, ocpp201j.ErrInvalidMessage) &&
		!errors.Is(err, ocpp201j.ErrUnsupportedMessageType) {
		t.Fatalf("%q: error wraps no sentinel: %v", data, err)
	}
}

// checkSameWire fails the test when marshaling the parsed message again
// does not give the same bytes.
func checkSameWire(
	t *testing.T,
	reparsed ocpp201j.Message,
	wireBytes []byte,
) {
	t.Helper()

	again, marshalErr := json.Marshal(reparsed)
	if marshalErr != nil {
		t.Fatalf("second marshal failed: %v", marshalErr)
	}

	if string(again) != string(wireBytes) {
		t.Fatalf("round-trip mismatch: %s vs %s", wireBytes, again)
	}
}
