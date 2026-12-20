//go:build !unit && !integration

package ocpp201j_test

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

const (
	// requestSuffix ends the name of the request of an Action.
	requestSuffix = "Request"
	// responseSuffix ends the name of the response of an Action.
	responseSuffix = "Response"
	// emptyObjectSeed is a Payload with no fields.
	emptyObjectSeed = "{}"
	// payloadNullSeed is the JSON literal null, used as a seed payload.
	payloadNullSeed = "null"
)

// payloadSeeds holds, for each of the 128 messages, valid payloads that
// meet its OCPP 2.0.1 Part 3 JSON schema: one with every field and, when
// it differs, one with the required fields only. The key is the name of
// the schema. testdata/payloads holds the same payloads.
//
//go:embed testdata/seeds/payloads.json
var payloadSeeds []byte

// payloadChecker decodes data as one message and checks the result.
type payloadChecker func(t *testing.T, data []byte)

// payloadEntry is a message name and its checker.
type payloadEntry struct {
	name  string
	check payloadChecker
}

// codec decodes and encodes one message P.
type codec[P any] struct {
	decode func(json.RawMessage) (P, error)
	encode func(P) (json.RawMessage, error)
}

// FuzzDecodePayload feeds random bytes to DecodeRequest or DecodeResponse
// of each of the 128 messages and verifies:
//   - it never panics;
//   - every error wraps [ocpp201j.ErrInvalidMessage] and holds a
//     [*ocpp201j.PayloadError] with an ErrorCode of Table 8;
//   - a payload that decodes also encodes, the encoded payload decodes
//     again, and encoding it again gives the same bytes.
//
// The first fuzz argument chooses the message.
func FuzzDecodePayload(f *testing.F) {
	entries := payloadEntries()

	var seeds map[string][]json.RawMessage

	err := json.Unmarshal(payloadSeeds, &seeds)
	if err != nil {
		f.Fatal(err)
	}

	for index, entry := range entries {
		if seeds[entry.name] == nil {
			f.Fatalf("no seed for %s", entry.name)
		}

		for _, seed := range seeds[entry.name] {
			f.Add(uint8(index), []byte(seed))
		}

		f.Add(uint8(index), []byte(emptyObjectSeed))
		f.Add(uint8(index), []byte(payloadNullSeed))
	}

	f.Fuzz(func(t *testing.T, index uint8, data []byte) {
		entries[int(index)%len(entries)].check(t, data)
	})
}

// requestChecker returns the payloadChecker of the request P.
func requestChecker[P ocpp201j.RequestPayload]() payloadChecker {
	return checkerFor(codec[P]{
		decode: ocpp201j.DecodeRequest[P],
		encode: ocpp201j.EncodeRequest[P],
	})
}

// responseChecker returns the payloadChecker of the response P.
func responseChecker[P ocpp201j.ResponsePayload]() payloadChecker {
	return checkerFor(codec[P]{
		decode: ocpp201j.DecodeResponse[P],
		encode: ocpp201j.EncodeResponse[P],
	})
}

// checkerFor returns the payloadChecker of the message that messages
// decodes and encodes.
func checkerFor[P any](messages codec[P]) payloadChecker {
	return func(t *testing.T, data []byte) {
		t.Helper()

		message, err := messages.decode(data)
		if err != nil {
			checkPayloadFault(t, data, err)

			return
		}

		encoded := encodePayload(t, data, messages, message)

		again, err := messages.decode(encoded)
		if err != nil {
			t.Fatalf("%s encoded as %s, which does not decode: %v",
				data, encoded, err)
		}

		encodedAgain := encodePayload(t, encoded, messages, again)
		if !bytes.Equal(encoded, encodedAgain) {
			t.Fatalf("%s encoded as %s, then as %s",
				data, encoded, encodedAgain)
		}
	}
}

// encodePayload encodes a message decoded from data, and fails t when the
// encoder returns an error.
func encodePayload[P any](
	t *testing.T,
	data []byte,
	messages codec[P],
	message P,
) json.RawMessage {
	t.Helper()

	encoded, err := messages.encode(message)
	if err != nil {
		t.Fatalf("%s decodes but does not encode: %v", data, err)
	}

	return encoded
}

// checkPayloadFault fails t when err does not wrap ErrInvalidMessage or
// holds no PayloadError with an ErrorCode of Table 8.
func checkPayloadFault(t *testing.T, data []byte, err error) {
	t.Helper()

	if !errors.Is(err, ocpp201j.ErrInvalidMessage) {
		t.Fatalf("%s: error does not wrap ErrInvalidMessage: %v", data, err)
	}

	var fault *ocpp201j.PayloadError
	if !errors.As(err, &fault) {
		t.Fatalf("%s: error holds no PayloadError: %v", data, err)
	}

	if !fault.ErrorCode.IsValid() {
		t.Fatalf("%s: ErrorCode %q is not in Table 8", data, fault.ErrorCode)
	}
}

// payloadEntries returns the checkers of the 128 messages, sorted by name:
// the name of the Action with the suffix Request or Response.
func payloadEntries() []payloadEntry {
	var entries []payloadEntry

	addCheckers(func(action string, request, response payloadChecker) {
		entries = append(entries,
			payloadEntry{name: action + requestSuffix, check: request},
			payloadEntry{name: action + responseSuffix, check: response},
		)
	})

	slices.SortFunc(entries, func(first, second payloadEntry) int {
		return strings.Compare(first.name, second.name)
	})

	return entries
}

// addChecker adds the checkers of the request and the response of an
// Action.
type addChecker func(action string, request, response payloadChecker)
