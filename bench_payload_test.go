//go:build !functional && !integration

package ocpp201j_test

import (
	"encoding/json"
	"testing"

	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/bootnotification"
	"github.com/evcorehq/ocpp201messages/heartbeat"
	"github.com/evcorehq/ocpp201messages/setchargingprofile"
	"github.com/evcorehq/ocpp201messages/transactionevent"
)

// Sample payloads that the payload benchmarks decode and encode.
const (
	heartbeatReq = `{}`
	bootReq      = `{"reason":"PowerUp","chargingStation":` +
		`{"model":"SingleSocketCharger","vendorName":"VendorX"}}`
	transactionEventReq = `{"eventType":"Updated",` +
		`"timestamp":"2026-12-20T12:00:00Z",` +
		`"triggerReason":"MeterValuePeriodic","seqNo":3,` +
		`"transactionInfo":{"transactionId":"tx-42",` +
		`"chargingState":"Charging"},"evse":{"id":1,"connectorId":1},` +
		`"meterValue":[{"timestamp":"2026-12-20T12:00:00Z",` +
		`"sampledValue":[{"value":1500,` +
		`"measurand":"Energy.Active.Import.Register"},` +
		`{"value":16.5,"measurand":"Current.Import","location":"Outlet"}]}]}`
	setChargingProfileReq = `{"evseId":1,"chargingProfile":{"id":12,` +
		`"stackLevel":0,"chargingProfilePurpose":"TxProfile",` +
		`"chargingProfileKind":"Absolute","transactionId":"tx-42",` +
		`"chargingSchedule":[{"id":1,"chargingRateUnit":"A",` +
		`"chargingSchedulePeriod":[{"startPeriod":0,"limit":16.5,` +
		`"numberPhases":3},{"startPeriod":1800,"limit":8}]}]}}`
	invalidPayload = `{"reason":1,"extra":true}`
)

// benchmarkDecodeRequest measures DecodeRequest of the request P on one
// payload.
func benchmarkDecodeRequest[P ocpp201j.RequestPayload](
	b *testing.B,
	payload string,
) {
	b.Helper()
	b.ReportAllocs()

	data := json.RawMessage(payload)

	for b.Loop() {
		_, _ = ocpp201j.DecodeRequest[P](data)
	}
}

// benchmarkEncodeRequest measures EncodeRequest of the request P decoded
// from one payload.
func benchmarkEncodeRequest[P ocpp201j.RequestPayload](
	b *testing.B,
	payload string,
) {
	b.Helper()
	b.ReportAllocs()

	message, decodeErr := ocpp201j.DecodeRequest[P](
		json.RawMessage(payload),
	)
	if decodeErr != nil {
		b.Fatal(decodeErr)
	}

	for b.Loop() {
		_, encodeErr := ocpp201j.EncodeRequest(message)
		if encodeErr != nil {
			b.Fatal(encodeErr)
		}
	}
}

func BenchmarkDecodeRequest_Heartbeat(b *testing.B) {
	benchmarkDecodeRequest[heartbeat.Request](b, heartbeatReq)
}

func BenchmarkDecodeRequest_BootNotification(b *testing.B) {
	benchmarkDecodeRequest[bootnotification.Request](b, bootReq)
}

func BenchmarkDecodeRequest_TransactionEvent(b *testing.B) {
	benchmarkDecodeRequest[transactionevent.Request](b, transactionEventReq)
}

func BenchmarkDecodeRequest_SetChargingProfile(b *testing.B) {
	benchmarkDecodeRequest[setchargingprofile.Request](
		b, setChargingProfileReq,
	)
}

func BenchmarkDecodeRequest_Invalid(b *testing.B) {
	benchmarkDecodeRequest[bootnotification.Request](b, invalidPayload)
}

func BenchmarkEncodeRequest_Heartbeat(b *testing.B) {
	benchmarkEncodeRequest[heartbeat.Request](b, heartbeatReq)
}

func BenchmarkEncodeRequest_BootNotification(b *testing.B) {
	benchmarkEncodeRequest[bootnotification.Request](b, bootReq)
}

func BenchmarkEncodeRequest_TransactionEvent(b *testing.B) {
	benchmarkEncodeRequest[transactionevent.Request](b, transactionEventReq)
}

func BenchmarkEncodeRequest_SetChargingProfile(b *testing.B) {
	benchmarkEncodeRequest[setchargingprofile.Request](
		b, setChargingProfileReq,
	)
}
