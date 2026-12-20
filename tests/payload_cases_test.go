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

// addAuthorizeCodecs adds the codecs of AuthorizeRequest and AuthorizeResponse.
func addAuthorizeCodecs(codecs codecTable) {
	addCodec(codecs, "AuthorizeRequest", requestCodec[authorize.Request])
	addCodec(codecs, "AuthorizeResponse", responseCodec[authorize.Response])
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

// addBootNotificationCodecs adds the codecs of BootNotificationRequest and
// BootNotificationResponse.
func addBootNotificationCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"BootNotificationRequest",
		requestCodec[bootnotification.Request],
	)
	addCodec(
		codecs,
		"BootNotificationResponse",
		responseCodec[bootnotification.Response],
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

// addClearCacheCodecs adds the codecs of ClearCacheRequest and
// ClearCacheResponse.
func addClearCacheCodecs(codecs codecTable) {
	addCodec(codecs, "ClearCacheRequest", requestCodec[clearcache.Request])
	addCodec(codecs, "ClearCacheResponse", responseCodec[clearcache.Response])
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

// addDataTransferCodecs adds the codecs of DataTransferRequest and
// DataTransferResponse.
func addDataTransferCodecs(codecs codecTable) {
	addCodec(codecs, "DataTransferRequest", requestCodec[datatransfer.Request])
	addCodec(
		codecs,
		"DataTransferResponse",
		responseCodec[datatransfer.Response],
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

// addGetLocalListVersionCodecs adds the codecs of GetLocalListVersionRequest
// and GetLocalListVersionResponse.
func addGetLocalListVersionCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"GetLocalListVersionRequest",
		requestCodec[getlocallistversion.Request],
	)
	addCodec(
		codecs,
		"GetLocalListVersionResponse",
		responseCodec[getlocallistversion.Response],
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

// addHeartbeatCodecs adds the codecs of HeartbeatRequest and HeartbeatResponse.
func addHeartbeatCodecs(codecs codecTable) {
	addCodec(codecs, "HeartbeatRequest", requestCodec[heartbeat.Request])
	addCodec(codecs, "HeartbeatResponse", responseCodec[heartbeat.Response])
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

// addSendLocalListCodecs adds the codecs of SendLocalListRequest and
// SendLocalListResponse.
func addSendLocalListCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"SendLocalListRequest",
		requestCodec[sendlocallist.Request],
	)
	addCodec(
		codecs,
		"SendLocalListResponse",
		responseCodec[sendlocallist.Response],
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

// addStatusNotificationCodecs adds the codecs of StatusNotificationRequest and
// StatusNotificationResponse.
func addStatusNotificationCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"StatusNotificationRequest",
		requestCodec[statusnotification.Request],
	)
	addCodec(
		codecs,
		"StatusNotificationResponse",
		responseCodec[statusnotification.Response],
	)
}

// addCoreCodecs adds the codecs of the core messages.
func addCoreCodecs(codecs codecTable) {
	addAuthorizeCodecs(codecs)
	addBootNotificationCodecs(codecs)
	addClearCacheCodecs(codecs)
	addDataTransferCodecs(codecs)
	addGetLocalListVersionCodecs(codecs)
	addHeartbeatCodecs(codecs)
	addSendLocalListCodecs(codecs)
	addStatusNotificationCodecs(codecs)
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

// addClearVariableMonitoringCodecs adds the codecs of
// ClearVariableMonitoringRequest and ClearVariableMonitoringResponse.
func addClearVariableMonitoringCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"ClearVariableMonitoringRequest",
		requestCodec[clearvariablemonitoring.Request],
	)
	addCodec(
		codecs,
		"ClearVariableMonitoringResponse",
		responseCodec[clearvariablemonitoring.Response],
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

// addCustomerInformationCodecs adds the codecs of CustomerInformationRequest
// and CustomerInformationResponse.
func addCustomerInformationCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"CustomerInformationRequest",
		requestCodec[customerinformation.Request],
	)
	addCodec(
		codecs,
		"CustomerInformationResponse",
		responseCodec[customerinformation.Response],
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

// addGetBaseReportCodecs adds the codecs of GetBaseReportRequest and
// GetBaseReportResponse.
func addGetBaseReportCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"GetBaseReportRequest",
		requestCodec[getbasereport.Request],
	)
	addCodec(
		codecs,
		"GetBaseReportResponse",
		responseCodec[getbasereport.Response],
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

// addGetLogCodecs adds the codecs of GetLogRequest and GetLogResponse.
func addGetLogCodecs(codecs codecTable) {
	addCodec(codecs, "GetLogRequest", requestCodec[getlog.Request])
	addCodec(codecs, "GetLogResponse", responseCodec[getlog.Response])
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

// addGetMonitoringReportCodecs adds the codecs of GetMonitoringReportRequest
// and GetMonitoringReportResponse.
func addGetMonitoringReportCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"GetMonitoringReportRequest",
		requestCodec[getmonitoringreport.Request],
	)
	addCodec(
		codecs,
		"GetMonitoringReportResponse",
		responseCodec[getmonitoringreport.Response],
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

// addGetReportCodecs adds the codecs of GetReportRequest and GetReportResponse.
func addGetReportCodecs(codecs codecTable) {
	addCodec(codecs, "GetReportRequest", requestCodec[getreport.Request])
	addCodec(codecs, "GetReportResponse", responseCodec[getreport.Response])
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

// addGetVariablesCodecs adds the codecs of GetVariablesRequest and
// GetVariablesResponse.
func addGetVariablesCodecs(codecs codecTable) {
	addCodec(codecs, "GetVariablesRequest", requestCodec[getvariables.Request])
	addCodec(
		codecs,
		"GetVariablesResponse",
		responseCodec[getvariables.Response],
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

// addLogStatusNotificationCodecs adds the codecs of
// LogStatusNotificationRequest and LogStatusNotificationResponse.
func addLogStatusNotificationCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"LogStatusNotificationRequest",
		requestCodec[logstatusnotification.Request],
	)
	addCodec(
		codecs,
		"LogStatusNotificationResponse",
		responseCodec[logstatusnotification.Response],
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

// addNotifyCustomerInformationCodecs adds the codecs of
// NotifyCustomerInformationRequest and NotifyCustomerInformationResponse.
func addNotifyCustomerInformationCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"NotifyCustomerInformationRequest",
		requestCodec[notifycustomerinformation.Request],
	)
	addCodec(
		codecs,
		"NotifyCustomerInformationResponse",
		responseCodec[notifycustomerinformation.Response],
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

// addNotifyEventCodecs adds the codecs of NotifyEventRequest and
// NotifyEventResponse.
func addNotifyEventCodecs(codecs codecTable) {
	addCodec(codecs, "NotifyEventRequest", requestCodec[notifyevent.Request])
	addCodec(codecs, "NotifyEventResponse", responseCodec[notifyevent.Response])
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

// addNotifyMonitoringReportCodecs adds the codecs of
// NotifyMonitoringReportRequest and NotifyMonitoringReportResponse.
func addNotifyMonitoringReportCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"NotifyMonitoringReportRequest",
		requestCodec[notifymonitoringreport.Request],
	)
	addCodec(
		codecs,
		"NotifyMonitoringReportResponse",
		responseCodec[notifymonitoringreport.Response],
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

// addNotifyReportCodecs adds the codecs of NotifyReportRequest and
// NotifyReportResponse.
func addNotifyReportCodecs(codecs codecTable) {
	addCodec(codecs, "NotifyReportRequest", requestCodec[notifyreport.Request])
	addCodec(
		codecs,
		"NotifyReportResponse",
		responseCodec[notifyreport.Response],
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

// addResetCodecs adds the codecs of ResetRequest and ResetResponse.
func addResetCodecs(codecs codecTable) {
	addCodec(codecs, "ResetRequest", requestCodec[reset.Request])
	addCodec(codecs, "ResetResponse", responseCodec[reset.Response])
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

// addSetMonitoringBaseCodecs adds the codecs of SetMonitoringBaseRequest and
// SetMonitoringBaseResponse.
func addSetMonitoringBaseCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"SetMonitoringBaseRequest",
		requestCodec[setmonitoringbase.Request],
	)
	addCodec(
		codecs,
		"SetMonitoringBaseResponse",
		responseCodec[setmonitoringbase.Response],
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

// addSetMonitoringLevelCodecs adds the codecs of SetMonitoringLevelRequest and
// SetMonitoringLevelResponse.
func addSetMonitoringLevelCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"SetMonitoringLevelRequest",
		requestCodec[setmonitoringlevel.Request],
	)
	addCodec(
		codecs,
		"SetMonitoringLevelResponse",
		responseCodec[setmonitoringlevel.Response],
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

// addSetNetworkProfileCodecs adds the codecs of SetNetworkProfileRequest and
// SetNetworkProfileResponse.
func addSetNetworkProfileCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"SetNetworkProfileRequest",
		requestCodec[setnetworkprofile.Request],
	)
	addCodec(
		codecs,
		"SetNetworkProfileResponse",
		responseCodec[setnetworkprofile.Response],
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

// addSetVariableMonitoringCodecs adds the codecs of
// SetVariableMonitoringRequest and SetVariableMonitoringResponse.
func addSetVariableMonitoringCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"SetVariableMonitoringRequest",
		requestCodec[setvariablemonitoring.Request],
	)
	addCodec(
		codecs,
		"SetVariableMonitoringResponse",
		responseCodec[setvariablemonitoring.Response],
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

// addSetVariablesCodecs adds the codecs of SetVariablesRequest and
// SetVariablesResponse.
func addSetVariablesCodecs(codecs codecTable) {
	addCodec(codecs, "SetVariablesRequest", requestCodec[setvariables.Request])
	addCodec(
		codecs,
		"SetVariablesResponse",
		responseCodec[setvariables.Response],
	)
}

// addProvisioningCodecs adds the codecs of the provisioning messages.
func addProvisioningCodecs(codecs codecTable) {
	addClearVariableMonitoringCodecs(codecs)
	addCustomerInformationCodecs(codecs)
	addGetBaseReportCodecs(codecs)
	addGetLogCodecs(codecs)
	addGetMonitoringReportCodecs(codecs)
	addGetReportCodecs(codecs)
	addGetVariablesCodecs(codecs)
	addLogStatusNotificationCodecs(codecs)
	addNotifyCustomerInformationCodecs(codecs)
	addNotifyEventCodecs(codecs)
	addNotifyMonitoringReportCodecs(codecs)
	addNotifyReportCodecs(codecs)
	addResetCodecs(codecs)
	addSetMonitoringBaseCodecs(codecs)
	addSetMonitoringLevelCodecs(codecs)
	addSetNetworkProfileCodecs(codecs)
	addSetVariableMonitoringCodecs(codecs)
	addSetVariablesCodecs(codecs)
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

// addCertificateSignedCodecs adds the codecs of CertificateSignedRequest and
// CertificateSignedResponse.
func addCertificateSignedCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"CertificateSignedRequest",
		requestCodec[certificatesigned.Request],
	)
	addCodec(
		codecs,
		"CertificateSignedResponse",
		responseCodec[certificatesigned.Response],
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

// addDeleteCertificateCodecs adds the codecs of DeleteCertificateRequest and
// DeleteCertificateResponse.
func addDeleteCertificateCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"DeleteCertificateRequest",
		requestCodec[deletecertificate.Request],
	)
	addCodec(
		codecs,
		"DeleteCertificateResponse",
		responseCodec[deletecertificate.Response],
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

// addGet15118EVCertificateCodecs adds the codecs of
// Get15118EVCertificateRequest and Get15118EVCertificateResponse.
func addGet15118EVCertificateCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"Get15118EVCertificateRequest",
		requestCodec[get15118evcertificate.Request],
	)
	addCodec(
		codecs,
		"Get15118EVCertificateResponse",
		responseCodec[get15118evcertificate.Response],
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

// addGetCertificateStatusCodecs adds the codecs of GetCertificateStatusRequest
// and GetCertificateStatusResponse.
func addGetCertificateStatusCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"GetCertificateStatusRequest",
		requestCodec[getcertificatestatus.Request],
	)
	addCodec(
		codecs,
		"GetCertificateStatusResponse",
		responseCodec[getcertificatestatus.Response],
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

// addGetInstalledCertificateIdsCodecs adds the codecs of
// GetInstalledCertificateIdsRequest and GetInstalledCertificateIdsResponse.
func addGetInstalledCertificateIdsCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"GetInstalledCertificateIdsRequest",
		requestCodec[getinstalledcertificateids.Request],
	)
	addCodec(
		codecs,
		"GetInstalledCertificateIdsResponse",
		responseCodec[getinstalledcertificateids.Response],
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

// addInstallCertificateCodecs adds the codecs of InstallCertificateRequest and
// InstallCertificateResponse.
func addInstallCertificateCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"InstallCertificateRequest",
		requestCodec[installcertificate.Request],
	)
	addCodec(
		codecs,
		"InstallCertificateResponse",
		responseCodec[installcertificate.Response],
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

// addSecurityEventNotificationCodecs adds the codecs of
// SecurityEventNotificationRequest and SecurityEventNotificationResponse.
func addSecurityEventNotificationCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"SecurityEventNotificationRequest",
		requestCodec[securityeventnotification.Request],
	)
	addCodec(
		codecs,
		"SecurityEventNotificationResponse",
		responseCodec[securityeventnotification.Response],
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

// addSignCertificateCodecs adds the codecs of SignCertificateRequest and
// SignCertificateResponse.
func addSignCertificateCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"SignCertificateRequest",
		requestCodec[signcertificate.Request],
	)
	addCodec(
		codecs,
		"SignCertificateResponse",
		responseCodec[signcertificate.Response],
	)
}

// addSecurityCodecs adds the codecs of the security messages.
func addSecurityCodecs(codecs codecTable) {
	addCertificateSignedCodecs(codecs)
	addDeleteCertificateCodecs(codecs)
	addGet15118EVCertificateCodecs(codecs)
	addGetCertificateStatusCodecs(codecs)
	addGetInstalledCertificateIdsCodecs(codecs)
	addInstallCertificateCodecs(codecs)
	addSecurityEventNotificationCodecs(codecs)
	addSignCertificateCodecs(codecs)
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

// addCancelReservationCodecs adds the codecs of CancelReservationRequest and
// CancelReservationResponse.
func addCancelReservationCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"CancelReservationRequest",
		requestCodec[cancelreservation.Request],
	)
	addCodec(
		codecs,
		"CancelReservationResponse",
		responseCodec[cancelreservation.Response],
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

// addChangeAvailabilityCodecs adds the codecs of ChangeAvailabilityRequest and
// ChangeAvailabilityResponse.
func addChangeAvailabilityCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"ChangeAvailabilityRequest",
		requestCodec[changeavailability.Request],
	)
	addCodec(
		codecs,
		"ChangeAvailabilityResponse",
		responseCodec[changeavailability.Response],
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

// addCostUpdatedCodecs adds the codecs of CostUpdatedRequest and
// CostUpdatedResponse.
func addCostUpdatedCodecs(codecs codecTable) {
	addCodec(codecs, "CostUpdatedRequest", requestCodec[costupdated.Request])
	addCodec(codecs, "CostUpdatedResponse", responseCodec[costupdated.Response])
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

// addGetTransactionStatusCodecs adds the codecs of GetTransactionStatusRequest
// and GetTransactionStatusResponse.
func addGetTransactionStatusCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"GetTransactionStatusRequest",
		requestCodec[gettransactionstatus.Request],
	)
	addCodec(
		codecs,
		"GetTransactionStatusResponse",
		responseCodec[gettransactionstatus.Response],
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

// addMeterValuesCodecs adds the codecs of MeterValuesRequest and
// MeterValuesResponse.
func addMeterValuesCodecs(codecs codecTable) {
	addCodec(codecs, "MeterValuesRequest", requestCodec[metervalues.Request])
	addCodec(codecs, "MeterValuesResponse", responseCodec[metervalues.Response])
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

// addRequestStartTransactionCodecs adds the codecs of
// RequestStartTransactionRequest and RequestStartTransactionResponse.
func addRequestStartTransactionCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"RequestStartTransactionRequest",
		requestCodec[requeststarttransaction.Request],
	)
	addCodec(
		codecs,
		"RequestStartTransactionResponse",
		responseCodec[requeststarttransaction.Response],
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

// addRequestStopTransactionCodecs adds the codecs of
// RequestStopTransactionRequest and RequestStopTransactionResponse.
func addRequestStopTransactionCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"RequestStopTransactionRequest",
		requestCodec[requeststoptransaction.Request],
	)
	addCodec(
		codecs,
		"RequestStopTransactionResponse",
		responseCodec[requeststoptransaction.Response],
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

// addReservationStatusUpdateCodecs adds the codecs of
// ReservationStatusUpdateRequest and ReservationStatusUpdateResponse.
func addReservationStatusUpdateCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"ReservationStatusUpdateRequest",
		requestCodec[reservationstatusupdate.Request],
	)
	addCodec(
		codecs,
		"ReservationStatusUpdateResponse",
		responseCodec[reservationstatusupdate.Response],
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

// addReserveNowCodecs adds the codecs of ReserveNowRequest and
// ReserveNowResponse.
func addReserveNowCodecs(codecs codecTable) {
	addCodec(codecs, "ReserveNowRequest", requestCodec[reservenow.Request])
	addCodec(codecs, "ReserveNowResponse", responseCodec[reservenow.Response])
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

// addTransactionEventCodecs adds the codecs of TransactionEventRequest and
// TransactionEventResponse.
func addTransactionEventCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"TransactionEventRequest",
		requestCodec[transactionevent.Request],
	)
	addCodec(
		codecs,
		"TransactionEventResponse",
		responseCodec[transactionevent.Response],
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

// addTriggerMessageCodecs adds the codecs of TriggerMessageRequest and
// TriggerMessageResponse.
func addTriggerMessageCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"TriggerMessageRequest",
		requestCodec[triggermessage.Request],
	)
	addCodec(
		codecs,
		"TriggerMessageResponse",
		responseCodec[triggermessage.Response],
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

// addUnlockConnectorCodecs adds the codecs of UnlockConnectorRequest and
// UnlockConnectorResponse.
func addUnlockConnectorCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"UnlockConnectorRequest",
		requestCodec[unlockconnector.Request],
	)
	addCodec(
		codecs,
		"UnlockConnectorResponse",
		responseCodec[unlockconnector.Response],
	)
}

// addTransactionsCodecs adds the codecs of the transactions messages.
func addTransactionsCodecs(codecs codecTable) {
	addCancelReservationCodecs(codecs)
	addChangeAvailabilityCodecs(codecs)
	addCostUpdatedCodecs(codecs)
	addGetTransactionStatusCodecs(codecs)
	addMeterValuesCodecs(codecs)
	addRequestStartTransactionCodecs(codecs)
	addRequestStopTransactionCodecs(codecs)
	addReservationStatusUpdateCodecs(codecs)
	addReserveNowCodecs(codecs)
	addTransactionEventCodecs(codecs)
	addTriggerMessageCodecs(codecs)
	addUnlockConnectorCodecs(codecs)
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

// addClearChargingProfileCodecs adds the codecs of ClearChargingProfileRequest
// and ClearChargingProfileResponse.
func addClearChargingProfileCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"ClearChargingProfileRequest",
		requestCodec[clearchargingprofile.Request],
	)
	addCodec(
		codecs,
		"ClearChargingProfileResponse",
		responseCodec[clearchargingprofile.Response],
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

// addClearedChargingLimitCodecs adds the codecs of ClearedChargingLimitRequest
// and ClearedChargingLimitResponse.
func addClearedChargingLimitCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"ClearedChargingLimitRequest",
		requestCodec[clearedcharginglimit.Request],
	)
	addCodec(
		codecs,
		"ClearedChargingLimitResponse",
		responseCodec[clearedcharginglimit.Response],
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

// addGetChargingProfilesCodecs adds the codecs of GetChargingProfilesRequest
// and GetChargingProfilesResponse.
func addGetChargingProfilesCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"GetChargingProfilesRequest",
		requestCodec[getchargingprofiles.Request],
	)
	addCodec(
		codecs,
		"GetChargingProfilesResponse",
		responseCodec[getchargingprofiles.Response],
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

// addGetCompositeScheduleCodecs adds the codecs of GetCompositeScheduleRequest
// and GetCompositeScheduleResponse.
func addGetCompositeScheduleCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"GetCompositeScheduleRequest",
		requestCodec[getcompositeschedule.Request],
	)
	addCodec(
		codecs,
		"GetCompositeScheduleResponse",
		responseCodec[getcompositeschedule.Response],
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

// addNotifyChargingLimitCodecs adds the codecs of NotifyChargingLimitRequest
// and NotifyChargingLimitResponse.
func addNotifyChargingLimitCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"NotifyChargingLimitRequest",
		requestCodec[notifycharginglimit.Request],
	)
	addCodec(
		codecs,
		"NotifyChargingLimitResponse",
		responseCodec[notifycharginglimit.Response],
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

// addNotifyEVChargingNeedsCodecs adds the codecs of
// NotifyEVChargingNeedsRequest and NotifyEVChargingNeedsResponse.
func addNotifyEVChargingNeedsCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"NotifyEVChargingNeedsRequest",
		requestCodec[notifyevchargingneeds.Request],
	)
	addCodec(
		codecs,
		"NotifyEVChargingNeedsResponse",
		responseCodec[notifyevchargingneeds.Response],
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

// addNotifyEVChargingScheduleCodecs adds the codecs of
// NotifyEVChargingScheduleRequest and NotifyEVChargingScheduleResponse.
func addNotifyEVChargingScheduleCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"NotifyEVChargingScheduleRequest",
		requestCodec[notifyevchargingschedule.Request],
	)
	addCodec(
		codecs,
		"NotifyEVChargingScheduleResponse",
		responseCodec[notifyevchargingschedule.Response],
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

// addReportChargingProfilesCodecs adds the codecs of
// ReportChargingProfilesRequest and ReportChargingProfilesResponse.
func addReportChargingProfilesCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"ReportChargingProfilesRequest",
		requestCodec[reportchargingprofiles.Request],
	)
	addCodec(
		codecs,
		"ReportChargingProfilesResponse",
		responseCodec[reportchargingprofiles.Response],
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

// addSetChargingProfileCodecs adds the codecs of SetChargingProfileRequest and
// SetChargingProfileResponse.
func addSetChargingProfileCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"SetChargingProfileRequest",
		requestCodec[setchargingprofile.Request],
	)
	addCodec(
		codecs,
		"SetChargingProfileResponse",
		responseCodec[setchargingprofile.Response],
	)
}

// addSmartChargingCodecs adds the codecs of the smart charging messages.
func addSmartChargingCodecs(codecs codecTable) {
	addClearChargingProfileCodecs(codecs)
	addClearedChargingLimitCodecs(codecs)
	addGetChargingProfilesCodecs(codecs)
	addGetCompositeScheduleCodecs(codecs)
	addNotifyChargingLimitCodecs(codecs)
	addNotifyEVChargingNeedsCodecs(codecs)
	addNotifyEVChargingScheduleCodecs(codecs)
	addReportChargingProfilesCodecs(codecs)
	addSetChargingProfileCodecs(codecs)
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

// addClearDisplayMessageCodecs adds the codecs of ClearDisplayMessageRequest
// and ClearDisplayMessageResponse.
func addClearDisplayMessageCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"ClearDisplayMessageRequest",
		requestCodec[cleardisplaymessage.Request],
	)
	addCodec(
		codecs,
		"ClearDisplayMessageResponse",
		responseCodec[cleardisplaymessage.Response],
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

// addFirmwareStatusNotificationCodecs adds the codecs of
// FirmwareStatusNotificationRequest and FirmwareStatusNotificationResponse.
func addFirmwareStatusNotificationCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"FirmwareStatusNotificationRequest",
		requestCodec[firmwarestatusnotification.Request],
	)
	addCodec(
		codecs,
		"FirmwareStatusNotificationResponse",
		responseCodec[firmwarestatusnotification.Response],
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

// addGetDisplayMessagesCodecs adds the codecs of GetDisplayMessagesRequest and
// GetDisplayMessagesResponse.
func addGetDisplayMessagesCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"GetDisplayMessagesRequest",
		requestCodec[getdisplaymessages.Request],
	)
	addCodec(
		codecs,
		"GetDisplayMessagesResponse",
		responseCodec[getdisplaymessages.Response],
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

// addNotifyDisplayMessagesCodecs adds the codecs of
// NotifyDisplayMessagesRequest and NotifyDisplayMessagesResponse.
func addNotifyDisplayMessagesCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"NotifyDisplayMessagesRequest",
		requestCodec[notifydisplaymessages.Request],
	)
	addCodec(
		codecs,
		"NotifyDisplayMessagesResponse",
		responseCodec[notifydisplaymessages.Response],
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

// addPublishFirmwareCodecs adds the codecs of PublishFirmwareRequest and
// PublishFirmwareResponse.
func addPublishFirmwareCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"PublishFirmwareRequest",
		requestCodec[publishfirmware.Request],
	)
	addCodec(
		codecs,
		"PublishFirmwareResponse",
		responseCodec[publishfirmware.Response],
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

// addPublishFirmwareStatusNotificationCodecs adds the codecs of
// PublishFirmwareStatusNotificationRequest and
// PublishFirmwareStatusNotificationResponse.
func addPublishFirmwareStatusNotificationCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"PublishFirmwareStatusNotificationRequest",
		requestCodec[publishfirmwarestatusnotification.Request],
	)
	addCodec(
		codecs,
		"PublishFirmwareStatusNotificationResponse",
		responseCodec[publishfirmwarestatusnotification.Response],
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

// addSetDisplayMessageCodecs adds the codecs of SetDisplayMessageRequest and
// SetDisplayMessageResponse.
func addSetDisplayMessageCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"SetDisplayMessageRequest",
		requestCodec[setdisplaymessage.Request],
	)
	addCodec(
		codecs,
		"SetDisplayMessageResponse",
		responseCodec[setdisplaymessage.Response],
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

// addUnpublishFirmwareCodecs adds the codecs of UnpublishFirmwareRequest and
// UnpublishFirmwareResponse.
func addUnpublishFirmwareCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"UnpublishFirmwareRequest",
		requestCodec[unpublishfirmware.Request],
	)
	addCodec(
		codecs,
		"UnpublishFirmwareResponse",
		responseCodec[unpublishfirmware.Response],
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

// addUpdateFirmwareCodecs adds the codecs of UpdateFirmwareRequest and
// UpdateFirmwareResponse.
func addUpdateFirmwareCodecs(codecs codecTable) {
	addCodec(
		codecs,
		"UpdateFirmwareRequest",
		requestCodec[updatefirmware.Request],
	)
	addCodec(
		codecs,
		"UpdateFirmwareResponse",
		responseCodec[updatefirmware.Response],
	)
}

// addFirmwareAndDisplayCodecs adds the codecs of the firmware and display
// messages.
func addFirmwareAndDisplayCodecs(codecs codecTable) {
	addClearDisplayMessageCodecs(codecs)
	addFirmwareStatusNotificationCodecs(codecs)
	addGetDisplayMessagesCodecs(codecs)
	addNotifyDisplayMessagesCodecs(codecs)
	addPublishFirmwareCodecs(codecs)
	addPublishFirmwareStatusNotificationCodecs(codecs)
	addSetDisplayMessageCodecs(codecs)
	addUnpublishFirmwareCodecs(codecs)
	addUpdateFirmwareCodecs(codecs)
}

// schemaCodecs maps the name of each schema, without .json, to the
// codec of its message.
func schemaCodecs() codecTable {
	codecs := codecTable{}

	addCoreCodecs(codecs)
	addProvisioningCodecs(codecs)
	addSecurityCodecs(codecs)
	addTransactionsCodecs(codecs)
	addSmartChargingCodecs(codecs)
	addFirmwareAndDisplayCodecs(codecs)

	return codecs
}
