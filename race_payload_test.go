//go:build !functional && !integration

package ocpp201j_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/setchargingprofile"
	"github.com/evcorehq/ocpp201messages/transactionevent"
)

const (
	// raceTransactionEventReq is a TransactionEventRequest with a meter value
	// and customData. The decimal value 1.5e3 encodes as 1500.
	raceTransactionEventReq = `{"eventType":"Updated",` +
		`"timestamp":"2026-12-20T12:00:00Z",` +
		`"triggerReason":"MeterValuePeriodic",` +
		`"seqNo":3,"transactionInfo":{"transactionId":"tx-42"},` +
		`"meterValue":[{"sampledValue":[{"value":1.5e3,` +
		`"customData":{"vendorId":"org.example","note":"x"}}],` +
		`"timestamp":"2026-12-20T12:00:00Z"}]}`
	// transactionEventEncoded is raceTransactionEventReq as EncodeRequest
	// writes it: fields in the order of the tables of Part 2, decimals in
	// decimal notation, customData properties sorted by name.
	transactionEventEncoded = `{"eventType":"Updated",` +
		`"timestamp":"2026-12-20T12:00:00Z",` +
		`"triggerReason":"MeterValuePeriodic",` +
		`"seqNo":3,"transactionInfo":{"transactionId":"tx-42"},` +
		`"meterValue":[{"timestamp":"2026-12-20T12:00:00Z",` +
		`"sampledValue":[{"value":1500,` +
		`"customData":{"note":"x","vendorId":"org.example"}}]}]}`
	// raceSetChargingProfileReq is a SetChargingProfileRequest with a decimal
	// limit.
	raceSetChargingProfileReq = `{"evseId":1,"chargingProfile":{"id":12,` +
		`"stackLevel":0,"chargingProfilePurpose":"TxDefaultProfile",` +
		`"chargingProfileKind":"Absolute","chargingSchedule":[{"id":1,` +
		`"chargingRateUnit":"A","chargingSchedulePeriod":` +
		`[{"startPeriod":0,"limit":16.5}]}]}}`
)

// TestDecodeRequest_Concurrent decodes and encodes payloads from many
// goroutines at the same time, from shared byte slices, and checks that
// every result is the same.
func TestDecodeRequest_Concurrent(t *testing.T) {
	t.Parallel()

	event := json.RawMessage(raceTransactionEventReq)
	profile := json.RawMessage(raceSetChargingProfileReq)

	runConcurrent(t, func(_ int, _ int) error {
		err := roundTrip[transactionevent.Request](
			event, transactionEventEncoded,
		)
		if err != nil {
			return err
		}

		return roundTrip[setchargingprofile.Request](
			profile, raceSetChargingProfileReq,
		)
	})
}

// TestEncodeRequest_ConcurrentSameMessage encodes one decoded message
// from many goroutines and checks that every result is the same.
func TestEncodeRequest_ConcurrentSameMessage(t *testing.T) {
	t.Parallel()

	message, decodeErr := ocpp201j.DecodeRequest[transactionevent.Request](
		json.RawMessage(raceTransactionEventReq),
	)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}

	runConcurrent(t, func(_ int, _ int) error {
		data, err := ocpp201j.EncodeRequest(message)
		if err != nil {
			return fmt.Errorf("encode: %w", err)
		}

		if string(data) != transactionEventEncoded {
			return fmt.Errorf("%w: %s", errMismatch, data)
		}

		return nil
	})
}

// roundTrip decodes payload as the request P, encodes it, and returns an
// error when the result is not want.
func roundTrip[P ocpp201j.RequestPayload](
	payload json.RawMessage,
	want string,
) error {
	message, err := ocpp201j.DecodeRequest[P](payload)
	if err != nil {
		return fmt.Errorf("decode %s: %w", payload, err)
	}

	data, err := ocpp201j.EncodeRequest(message)
	if err != nil {
		return fmt.Errorf("encode %s: %w", payload, err)
	}

	if string(data) != want {
		return fmt.Errorf("%w: %s", errMismatch, data)
	}

	return nil
}
