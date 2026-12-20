package ocpp201j_test

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/authorize"
	"github.com/aasanchez/ocpp201messages/bootnotification"
	"github.com/aasanchez/ocpp201messages/clearcache"
	"github.com/aasanchez/ocpp201messages/datatransfer"
	"github.com/aasanchez/ocpp201messages/getlocallistversion"
	"github.com/aasanchez/ocpp201messages/heartbeat"
	"github.com/aasanchez/ocpp201messages/sendlocallist"
	"github.com/aasanchez/ocpp201messages/statusnotification"
)

func TestPayload_AuthorizeRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(t, "AuthorizeRequest", roundTripRequest[authorize.Request])
}

func TestPayload_AuthorizeResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"AuthorizeResponse",
		roundTripResponse[authorize.Response],
	)
}

func TestPayload_BootNotificationRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"BootNotificationRequest",
		roundTripRequest[bootnotification.Request],
	)
}

func TestPayload_BootNotificationResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"BootNotificationResponse",
		roundTripResponse[bootnotification.Response],
	)
}

func TestPayload_ClearCacheRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(t, "ClearCacheRequest", roundTripRequest[clearcache.Request])
}

func TestPayload_ClearCacheResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ClearCacheResponse",
		roundTripResponse[clearcache.Response],
	)
}

func TestPayload_DataTransferRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"DataTransferRequest",
		roundTripRequest[datatransfer.Request],
	)
}

func TestPayload_DataTransferResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"DataTransferResponse",
		roundTripResponse[datatransfer.Response],
	)
}

func TestPayload_GetLocalListVersionRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetLocalListVersionRequest",
		roundTripRequest[getlocallistversion.Request],
	)
}

func TestPayload_GetLocalListVersionResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetLocalListVersionResponse",
		roundTripResponse[getlocallistversion.Response],
	)
}

func TestPayload_HeartbeatRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(t, "HeartbeatRequest", roundTripRequest[heartbeat.Request])
}

func TestPayload_HeartbeatResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"HeartbeatResponse",
		roundTripResponse[heartbeat.Response],
	)
}

func TestPayload_SendLocalListRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SendLocalListRequest",
		roundTripRequest[sendlocallist.Request],
	)
}

func TestPayload_SendLocalListResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SendLocalListResponse",
		roundTripResponse[sendlocallist.Response],
	)
}

func TestPayload_StatusNotificationRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"StatusNotificationRequest",
		roundTripRequest[statusnotification.Request],
	)
}

func TestPayload_StatusNotificationResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"StatusNotificationResponse",
		roundTripResponse[statusnotification.Response],
	)
}
