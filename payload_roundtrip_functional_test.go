//go:build !unit && !integration

package ocpp201j_test

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

// payloadsDir holds a payload file for each message.
const payloadsDir = "testdata/payloads"

// payloadFile holds two payloads of one message: one with every field,
// each list with one item, and one with the required fields only.
type payloadFile struct {
	Full    json.RawMessage `json:"full"`
	Minimal json.RawMessage `json:"minimal"`
}

// roundTripRequest decodes payload as the request P, encodes the result and
// fails the test unless the result is the same JSON value as payload.
func roundTripRequest[P ocpp201j.RequestPayload](
	t *testing.T,
	payload json.RawMessage,
) {
	t.Helper()

	value, err := ocpp201j.DecodeRequest[P](payload)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	encoded, err := ocpp201j.EncodeRequest(value)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	requireSameJSON(t, encoded, payload)
}

// roundTripResponse is roundTripRequest for the response P.
func roundTripResponse[P ocpp201j.ResponsePayload](
	t *testing.T,
	payload json.RawMessage,
) {
	t.Helper()

	value, err := ocpp201j.DecodeResponse[P](payload)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	encoded, err := ocpp201j.EncodeResponse(value)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	requireSameJSON(t, encoded, payload)
}

// requireSameJSON fails the test unless got and want hold the same JSON
// value. The order of the properties of an object does not count.
func requireSameJSON(t *testing.T, got, want json.RawMessage) {
	t.Helper()

	if !bytes.Equal(normalJSON(t, got), normalJSON(t, want)) {
		t.Fatalf("round trip:\n got %s\nwant %s", got, want)
	}
}

// normalJSON returns data with the properties of each object sorted by
// name and no whitespace.
func normalJSON(t *testing.T, data json.RawMessage) []byte {
	t.Helper()

	var value any

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	err := decoder.Decode(&value)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	normal, err := json.Marshal(value)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return normal
}

// readPayloadFile returns the payloads of the message name, from
// testdata/payloads, or fails the test.
func readPayloadFile(t *testing.T, name string) payloadFile {
	t.Helper()

	data, err := fs.ReadFile(os.DirFS(payloadsDir), name+".json")
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	var file payloadFile

	err = json.Unmarshal(data, &file)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return file
}

// checkRoundTrip runs check, the round trip of the type of the message
// name, on each payload of its file in testdata/payloads.
func checkRoundTrip(
	t *testing.T,
	name string,
	check func(t *testing.T, payload json.RawMessage),
) {
	t.Helper()

	file := readPayloadFile(t, name)

	t.Run("full", func(t *testing.T) {
		t.Parallel()
		check(t, file.Full)
	})
	t.Run("minimal", func(t *testing.T) {
		t.Parallel()
		check(t, file.Minimal)
	})
}
