package ocpp201j_test

import (
	"testing"

	"github.com/aasanchez/ocpp201messages/authorize"
	"github.com/aasanchez/ocpp201messages/bootnotification"
	"github.com/aasanchez/ocpp201messages/cancelreservation"
	"github.com/aasanchez/ocpp201messages/certificatesigned"
	"github.com/aasanchez/ocpp201messages/changeavailability"
	"github.com/aasanchez/ocpp201messages/clearcache"
	"github.com/aasanchez/ocpp201messages/clearchargingprofile"
	"github.com/aasanchez/ocpp201messages/cleardisplaymessage"
	"github.com/aasanchez/ocpp201messages/clearedcharginglimit"
	"github.com/aasanchez/ocpp201messages/clearvariablemonitoring"
	"github.com/aasanchez/ocpp201messages/costupdated"
	"github.com/aasanchez/ocpp201messages/customerinformation"
	"github.com/aasanchez/ocpp201messages/datatransfer"
	"github.com/aasanchez/ocpp201messages/deletecertificate"
	"github.com/aasanchez/ocpp201messages/firmwarestatusnotification"
	"github.com/aasanchez/ocpp201messages/get15118evcertificate"
	"github.com/aasanchez/ocpp201messages/getbasereport"
	"github.com/aasanchez/ocpp201messages/getcertificatestatus"
	"github.com/aasanchez/ocpp201messages/getchargingprofiles"
	"github.com/aasanchez/ocpp201messages/getcompositeschedule"
	"github.com/aasanchez/ocpp201messages/getdisplaymessages"
	"github.com/aasanchez/ocpp201messages/getinstalledcertificateids"
	"github.com/aasanchez/ocpp201messages/getlocallistversion"
	"github.com/aasanchez/ocpp201messages/getlog"
	"github.com/aasanchez/ocpp201messages/getmonitoringreport"
	"github.com/aasanchez/ocpp201messages/getreport"
	"github.com/aasanchez/ocpp201messages/gettransactionstatus"
	"github.com/aasanchez/ocpp201messages/getvariables"
	"github.com/aasanchez/ocpp201messages/heartbeat"
	"github.com/aasanchez/ocpp201messages/installcertificate"
	"github.com/aasanchez/ocpp201messages/logstatusnotification"
	"github.com/aasanchez/ocpp201messages/metervalues"
	"github.com/aasanchez/ocpp201messages/notifycharginglimit"
	"github.com/aasanchez/ocpp201messages/notifycustomerinformation"
	"github.com/aasanchez/ocpp201messages/notifydisplaymessages"
	"github.com/aasanchez/ocpp201messages/notifyevchargingneeds"
	"github.com/aasanchez/ocpp201messages/notifyevchargingschedule"
	"github.com/aasanchez/ocpp201messages/notifyevent"
	"github.com/aasanchez/ocpp201messages/notifymonitoringreport"
	"github.com/aasanchez/ocpp201messages/notifyreport"
	"github.com/aasanchez/ocpp201messages/publishfirmware"
	"github.com/aasanchez/ocpp201messages/publishfirmwarestatusnotification"
	"github.com/aasanchez/ocpp201messages/reportchargingprofiles"
	"github.com/aasanchez/ocpp201messages/requeststarttransaction"
	"github.com/aasanchez/ocpp201messages/requeststoptransaction"
	"github.com/aasanchez/ocpp201messages/reservationstatusupdate"
	"github.com/aasanchez/ocpp201messages/reservenow"
	"github.com/aasanchez/ocpp201messages/reset"
	"github.com/aasanchez/ocpp201messages/securityeventnotification"
	"github.com/aasanchez/ocpp201messages/sendlocallist"
	"github.com/aasanchez/ocpp201messages/setchargingprofile"
	"github.com/aasanchez/ocpp201messages/setdisplaymessage"
	"github.com/aasanchez/ocpp201messages/setmonitoringbase"
	"github.com/aasanchez/ocpp201messages/setmonitoringlevel"
	"github.com/aasanchez/ocpp201messages/setnetworkprofile"
	"github.com/aasanchez/ocpp201messages/setvariablemonitoring"
	"github.com/aasanchez/ocpp201messages/setvariables"
	"github.com/aasanchez/ocpp201messages/signcertificate"
	"github.com/aasanchez/ocpp201messages/statusnotification"
	"github.com/aasanchez/ocpp201messages/transactionevent"
	"github.com/aasanchez/ocpp201messages/triggermessage"
	"github.com/aasanchez/ocpp201messages/unlockconnector"
	"github.com/aasanchez/ocpp201messages/unpublishfirmware"
	"github.com/aasanchez/ocpp201messages/updatefirmware"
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

func TestPayload_ClearVariableMonitoringRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ClearVariableMonitoringRequest",
		roundTripRequest[clearvariablemonitoring.Request],
	)
}

func TestPayload_ClearVariableMonitoringResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ClearVariableMonitoringResponse",
		roundTripResponse[clearvariablemonitoring.Response],
	)
}

func TestPayload_CustomerInformationRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"CustomerInformationRequest",
		roundTripRequest[customerinformation.Request],
	)
}

func TestPayload_CustomerInformationResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"CustomerInformationResponse",
		roundTripResponse[customerinformation.Response],
	)
}

func TestPayload_GetBaseReportRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetBaseReportRequest",
		roundTripRequest[getbasereport.Request],
	)
}

func TestPayload_GetBaseReportResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetBaseReportResponse",
		roundTripResponse[getbasereport.Response],
	)
}

func TestPayload_GetLogRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(t, "GetLogRequest", roundTripRequest[getlog.Request])
}

func TestPayload_GetLogResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(t, "GetLogResponse", roundTripResponse[getlog.Response])
}

func TestPayload_GetMonitoringReportRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetMonitoringReportRequest",
		roundTripRequest[getmonitoringreport.Request],
	)
}

func TestPayload_GetMonitoringReportResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetMonitoringReportResponse",
		roundTripResponse[getmonitoringreport.Response],
	)
}

func TestPayload_GetReportRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(t, "GetReportRequest", roundTripRequest[getreport.Request])
}

func TestPayload_GetReportResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetReportResponse",
		roundTripResponse[getreport.Response],
	)
}

func TestPayload_GetVariablesRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetVariablesRequest",
		roundTripRequest[getvariables.Request],
	)
}

func TestPayload_GetVariablesResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetVariablesResponse",
		roundTripResponse[getvariables.Response],
	)
}

func TestPayload_LogStatusNotificationRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"LogStatusNotificationRequest",
		roundTripRequest[logstatusnotification.Request],
	)
}

func TestPayload_LogStatusNotificationResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"LogStatusNotificationResponse",
		roundTripResponse[logstatusnotification.Response],
	)
}

func TestPayload_NotifyCustomerInformationRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyCustomerInformationRequest",
		roundTripRequest[notifycustomerinformation.Request],
	)
}

func TestPayload_NotifyCustomerInformationResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyCustomerInformationResponse",
		roundTripResponse[notifycustomerinformation.Response],
	)
}

func TestPayload_NotifyEventRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyEventRequest",
		roundTripRequest[notifyevent.Request],
	)
}

func TestPayload_NotifyEventResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyEventResponse",
		roundTripResponse[notifyevent.Response],
	)
}

func TestPayload_NotifyMonitoringReportRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyMonitoringReportRequest",
		roundTripRequest[notifymonitoringreport.Request],
	)
}

func TestPayload_NotifyMonitoringReportResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyMonitoringReportResponse",
		roundTripResponse[notifymonitoringreport.Response],
	)
}

func TestPayload_NotifyReportRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyReportRequest",
		roundTripRequest[notifyreport.Request],
	)
}

func TestPayload_NotifyReportResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyReportResponse",
		roundTripResponse[notifyreport.Response],
	)
}

func TestPayload_ResetRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(t, "ResetRequest", roundTripRequest[reset.Request])
}

func TestPayload_ResetResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(t, "ResetResponse", roundTripResponse[reset.Response])
}

func TestPayload_SetMonitoringBaseRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetMonitoringBaseRequest",
		roundTripRequest[setmonitoringbase.Request],
	)
}

func TestPayload_SetMonitoringBaseResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetMonitoringBaseResponse",
		roundTripResponse[setmonitoringbase.Response],
	)
}

func TestPayload_SetMonitoringLevelRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetMonitoringLevelRequest",
		roundTripRequest[setmonitoringlevel.Request],
	)
}

func TestPayload_SetMonitoringLevelResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetMonitoringLevelResponse",
		roundTripResponse[setmonitoringlevel.Response],
	)
}

func TestPayload_SetNetworkProfileRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetNetworkProfileRequest",
		roundTripRequest[setnetworkprofile.Request],
	)
}

func TestPayload_SetNetworkProfileResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetNetworkProfileResponse",
		roundTripResponse[setnetworkprofile.Response],
	)
}

func TestPayload_SetVariableMonitoringRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetVariableMonitoringRequest",
		roundTripRequest[setvariablemonitoring.Request],
	)
}

func TestPayload_SetVariableMonitoringResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetVariableMonitoringResponse",
		roundTripResponse[setvariablemonitoring.Response],
	)
}

func TestPayload_SetVariablesRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetVariablesRequest",
		roundTripRequest[setvariables.Request],
	)
}

func TestPayload_SetVariablesResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetVariablesResponse",
		roundTripResponse[setvariables.Response],
	)
}

func TestPayload_CertificateSignedRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"CertificateSignedRequest",
		roundTripRequest[certificatesigned.Request],
	)
}

func TestPayload_CertificateSignedResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"CertificateSignedResponse",
		roundTripResponse[certificatesigned.Response],
	)
}

func TestPayload_DeleteCertificateRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"DeleteCertificateRequest",
		roundTripRequest[deletecertificate.Request],
	)
}

func TestPayload_DeleteCertificateResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"DeleteCertificateResponse",
		roundTripResponse[deletecertificate.Response],
	)
}

func TestPayload_Get15118EVCertificateRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"Get15118EVCertificateRequest",
		roundTripRequest[get15118evcertificate.Request],
	)
}

func TestPayload_Get15118EVCertificateResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"Get15118EVCertificateResponse",
		roundTripResponse[get15118evcertificate.Response],
	)
}

func TestPayload_GetCertificateStatusRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetCertificateStatusRequest",
		roundTripRequest[getcertificatestatus.Request],
	)
}

func TestPayload_GetCertificateStatusResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetCertificateStatusResponse",
		roundTripResponse[getcertificatestatus.Response],
	)
}

func TestPayload_GetInstalledCertificateIdsRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetInstalledCertificateIdsRequest",
		roundTripRequest[getinstalledcertificateids.Request],
	)
}

func TestPayload_GetInstalledCertificateIdsResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetInstalledCertificateIdsResponse",
		roundTripResponse[getinstalledcertificateids.Response],
	)
}

func TestPayload_InstallCertificateRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"InstallCertificateRequest",
		roundTripRequest[installcertificate.Request],
	)
}

func TestPayload_InstallCertificateResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"InstallCertificateResponse",
		roundTripResponse[installcertificate.Response],
	)
}

func TestPayload_SecurityEventNotificationRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SecurityEventNotificationRequest",
		roundTripRequest[securityeventnotification.Request],
	)
}

func TestPayload_SecurityEventNotificationResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SecurityEventNotificationResponse",
		roundTripResponse[securityeventnotification.Response],
	)
}

func TestPayload_SignCertificateRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SignCertificateRequest",
		roundTripRequest[signcertificate.Request],
	)
}

func TestPayload_SignCertificateResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SignCertificateResponse",
		roundTripResponse[signcertificate.Response],
	)
}

func TestPayload_CancelReservationRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"CancelReservationRequest",
		roundTripRequest[cancelreservation.Request],
	)
}

func TestPayload_CancelReservationResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"CancelReservationResponse",
		roundTripResponse[cancelreservation.Response],
	)
}

func TestPayload_ChangeAvailabilityRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ChangeAvailabilityRequest",
		roundTripRequest[changeavailability.Request],
	)
}

func TestPayload_ChangeAvailabilityResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ChangeAvailabilityResponse",
		roundTripResponse[changeavailability.Response],
	)
}

func TestPayload_CostUpdatedRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"CostUpdatedRequest",
		roundTripRequest[costupdated.Request],
	)
}

func TestPayload_CostUpdatedResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"CostUpdatedResponse",
		roundTripResponse[costupdated.Response],
	)
}

func TestPayload_GetTransactionStatusRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetTransactionStatusRequest",
		roundTripRequest[gettransactionstatus.Request],
	)
}

func TestPayload_GetTransactionStatusResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetTransactionStatusResponse",
		roundTripResponse[gettransactionstatus.Response],
	)
}

func TestPayload_MeterValuesRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"MeterValuesRequest",
		roundTripRequest[metervalues.Request],
	)
}

func TestPayload_MeterValuesResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"MeterValuesResponse",
		roundTripResponse[metervalues.Response],
	)
}

func TestPayload_RequestStartTransactionRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"RequestStartTransactionRequest",
		roundTripRequest[requeststarttransaction.Request],
	)
}

func TestPayload_RequestStartTransactionResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"RequestStartTransactionResponse",
		roundTripResponse[requeststarttransaction.Response],
	)
}

func TestPayload_RequestStopTransactionRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"RequestStopTransactionRequest",
		roundTripRequest[requeststoptransaction.Request],
	)
}

func TestPayload_RequestStopTransactionResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"RequestStopTransactionResponse",
		roundTripResponse[requeststoptransaction.Response],
	)
}

func TestPayload_ReservationStatusUpdateRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ReservationStatusUpdateRequest",
		roundTripRequest[reservationstatusupdate.Request],
	)
}

func TestPayload_ReservationStatusUpdateResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ReservationStatusUpdateResponse",
		roundTripResponse[reservationstatusupdate.Response],
	)
}

func TestPayload_ReserveNowRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(t, "ReserveNowRequest", roundTripRequest[reservenow.Request])
}

func TestPayload_ReserveNowResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ReserveNowResponse",
		roundTripResponse[reservenow.Response],
	)
}

func TestPayload_TransactionEventRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"TransactionEventRequest",
		roundTripRequest[transactionevent.Request],
	)
}

func TestPayload_TransactionEventResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"TransactionEventResponse",
		roundTripResponse[transactionevent.Response],
	)
}

func TestPayload_TriggerMessageRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"TriggerMessageRequest",
		roundTripRequest[triggermessage.Request],
	)
}

func TestPayload_TriggerMessageResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"TriggerMessageResponse",
		roundTripResponse[triggermessage.Response],
	)
}

func TestPayload_UnlockConnectorRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"UnlockConnectorRequest",
		roundTripRequest[unlockconnector.Request],
	)
}

func TestPayload_UnlockConnectorResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"UnlockConnectorResponse",
		roundTripResponse[unlockconnector.Response],
	)
}

func TestPayload_ClearChargingProfileRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ClearChargingProfileRequest",
		roundTripRequest[clearchargingprofile.Request],
	)
}

func TestPayload_ClearChargingProfileResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ClearChargingProfileResponse",
		roundTripResponse[clearchargingprofile.Response],
	)
}

func TestPayload_ClearedChargingLimitRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ClearedChargingLimitRequest",
		roundTripRequest[clearedcharginglimit.Request],
	)
}

func TestPayload_ClearedChargingLimitResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ClearedChargingLimitResponse",
		roundTripResponse[clearedcharginglimit.Response],
	)
}

func TestPayload_GetChargingProfilesRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetChargingProfilesRequest",
		roundTripRequest[getchargingprofiles.Request],
	)
}

func TestPayload_GetChargingProfilesResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetChargingProfilesResponse",
		roundTripResponse[getchargingprofiles.Response],
	)
}

func TestPayload_GetCompositeScheduleRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetCompositeScheduleRequest",
		roundTripRequest[getcompositeschedule.Request],
	)
}

func TestPayload_GetCompositeScheduleResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetCompositeScheduleResponse",
		roundTripResponse[getcompositeschedule.Response],
	)
}

func TestPayload_NotifyChargingLimitRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyChargingLimitRequest",
		roundTripRequest[notifycharginglimit.Request],
	)
}

func TestPayload_NotifyChargingLimitResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyChargingLimitResponse",
		roundTripResponse[notifycharginglimit.Response],
	)
}

func TestPayload_NotifyEVChargingNeedsRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyEVChargingNeedsRequest",
		roundTripRequest[notifyevchargingneeds.Request],
	)
}

func TestPayload_NotifyEVChargingNeedsResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyEVChargingNeedsResponse",
		roundTripResponse[notifyevchargingneeds.Response],
	)
}

func TestPayload_NotifyEVChargingScheduleRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyEVChargingScheduleRequest",
		roundTripRequest[notifyevchargingschedule.Request],
	)
}

func TestPayload_NotifyEVChargingScheduleResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyEVChargingScheduleResponse",
		roundTripResponse[notifyevchargingschedule.Response],
	)
}

func TestPayload_ReportChargingProfilesRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ReportChargingProfilesRequest",
		roundTripRequest[reportchargingprofiles.Request],
	)
}

func TestPayload_ReportChargingProfilesResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ReportChargingProfilesResponse",
		roundTripResponse[reportchargingprofiles.Response],
	)
}

func TestPayload_SetChargingProfileRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetChargingProfileRequest",
		roundTripRequest[setchargingprofile.Request],
	)
}

func TestPayload_SetChargingProfileResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetChargingProfileResponse",
		roundTripResponse[setchargingprofile.Response],
	)
}

func TestPayload_ClearDisplayMessageRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ClearDisplayMessageRequest",
		roundTripRequest[cleardisplaymessage.Request],
	)
}

func TestPayload_ClearDisplayMessageResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"ClearDisplayMessageResponse",
		roundTripResponse[cleardisplaymessage.Response],
	)
}

func TestPayload_FirmwareStatusNotificationRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"FirmwareStatusNotificationRequest",
		roundTripRequest[firmwarestatusnotification.Request],
	)
}

func TestPayload_FirmwareStatusNotificationResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"FirmwareStatusNotificationResponse",
		roundTripResponse[firmwarestatusnotification.Response],
	)
}

func TestPayload_GetDisplayMessagesRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetDisplayMessagesRequest",
		roundTripRequest[getdisplaymessages.Request],
	)
}

func TestPayload_GetDisplayMessagesResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"GetDisplayMessagesResponse",
		roundTripResponse[getdisplaymessages.Response],
	)
}

func TestPayload_NotifyDisplayMessagesRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyDisplayMessagesRequest",
		roundTripRequest[notifydisplaymessages.Request],
	)
}

func TestPayload_NotifyDisplayMessagesResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"NotifyDisplayMessagesResponse",
		roundTripResponse[notifydisplaymessages.Response],
	)
}

func TestPayload_PublishFirmwareRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"PublishFirmwareRequest",
		roundTripRequest[publishfirmware.Request],
	)
}

func TestPayload_PublishFirmwareResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"PublishFirmwareResponse",
		roundTripResponse[publishfirmware.Response],
	)
}

func TestPayload_PublishFirmwareStatusNotificationRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"PublishFirmwareStatusNotificationRequest",
		roundTripRequest[publishfirmwarestatusnotification.Request],
	)
}

func TestPayload_PublishFirmwareStatusNotificationResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"PublishFirmwareStatusNotificationResponse",
		roundTripResponse[publishfirmwarestatusnotification.Response],
	)
}

func TestPayload_SetDisplayMessageRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetDisplayMessageRequest",
		roundTripRequest[setdisplaymessage.Request],
	)
}

func TestPayload_SetDisplayMessageResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"SetDisplayMessageResponse",
		roundTripResponse[setdisplaymessage.Response],
	)
}

func TestPayload_UnpublishFirmwareRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"UnpublishFirmwareRequest",
		roundTripRequest[unpublishfirmware.Request],
	)
}

func TestPayload_UnpublishFirmwareResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"UnpublishFirmwareResponse",
		roundTripResponse[unpublishfirmware.Response],
	)
}

func TestPayload_UpdateFirmwareRequest(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"UpdateFirmwareRequest",
		roundTripRequest[updatefirmware.Request],
	)
}

func TestPayload_UpdateFirmwareResponse(t *testing.T) {
	t.Parallel()

	checkRoundTrip(
		t,
		"UpdateFirmwareResponse",
		roundTripResponse[updatefirmware.Response],
	)
}
