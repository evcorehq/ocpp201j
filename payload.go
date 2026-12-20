package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/authorize"
	"github.com/aasanchez/ocpp201messages/bootnotification"
	"github.com/aasanchez/ocpp201messages/cancelreservation"
	"github.com/aasanchez/ocpp201messages/certificatesigned"
	"github.com/aasanchez/ocpp201messages/changeavailability"
	"github.com/aasanchez/ocpp201messages/clearcache"
	"github.com/aasanchez/ocpp201messages/clearvariablemonitoring"
	"github.com/aasanchez/ocpp201messages/costupdated"
	"github.com/aasanchez/ocpp201messages/customerinformation"
	"github.com/aasanchez/ocpp201messages/datatransfer"
	"github.com/aasanchez/ocpp201messages/deletecertificate"
	"github.com/aasanchez/ocpp201messages/get15118evcertificate"
	"github.com/aasanchez/ocpp201messages/getbasereport"
	"github.com/aasanchez/ocpp201messages/getcertificatestatus"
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
	"github.com/aasanchez/ocpp201messages/notifycustomerinformation"
	"github.com/aasanchez/ocpp201messages/notifyevent"
	"github.com/aasanchez/ocpp201messages/notifymonitoringreport"
	"github.com/aasanchez/ocpp201messages/notifyreport"
	"github.com/aasanchez/ocpp201messages/requeststarttransaction"
	"github.com/aasanchez/ocpp201messages/requeststoptransaction"
	"github.com/aasanchez/ocpp201messages/reservationstatusupdate"
	"github.com/aasanchez/ocpp201messages/reservenow"
	"github.com/aasanchez/ocpp201messages/reset"
	"github.com/aasanchez/ocpp201messages/securityeventnotification"
	"github.com/aasanchez/ocpp201messages/sendlocallist"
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
)

// RequestPayload is the set of OCPP 2.0.1 requests that [DecodeRequest]
// and [EncodeRequest] read and write: the Request of each Action, as the
// packages of github.com/aasanchez/ocpp201messages define it (Part 2,
// chapter 1). The Payload of a [Call] is the Request of its Action.
type RequestPayload interface {
	authorize.Request |
		bootnotification.Request |
		cancelreservation.Request |
		certificatesigned.Request |
		changeavailability.Request |
		clearcache.Request |
		clearvariablemonitoring.Request |
		costupdated.Request |
		customerinformation.Request |
		datatransfer.Request |
		deletecertificate.Request |
		get15118evcertificate.Request |
		getbasereport.Request |
		getcertificatestatus.Request |
		getinstalledcertificateids.Request |
		getlocallistversion.Request |
		getlog.Request |
		getmonitoringreport.Request |
		getreport.Request |
		gettransactionstatus.Request |
		getvariables.Request |
		heartbeat.Request |
		installcertificate.Request |
		logstatusnotification.Request |
		metervalues.Request |
		notifycustomerinformation.Request |
		notifyevent.Request |
		notifymonitoringreport.Request |
		notifyreport.Request |
		requeststarttransaction.Request |
		requeststoptransaction.Request |
		reservationstatusupdate.Request |
		reservenow.Request |
		reset.Request |
		securityeventnotification.Request |
		sendlocallist.Request |
		setmonitoringbase.Request |
		setmonitoringlevel.Request |
		setnetworkprofile.Request |
		setvariablemonitoring.Request |
		setvariables.Request |
		signcertificate.Request |
		statusnotification.Request |
		transactionevent.Request |
		triggermessage.Request |
		unlockconnector.Request
}

// ResponsePayload is the set of OCPP 2.0.1 responses that [DecodeResponse]
// and [EncodeResponse] read and write: the Response of each Action. The
// Payload of a [CallResult] is the Response of the Action of the Call it
// answers.
type ResponsePayload interface {
	authorize.Response |
		bootnotification.Response |
		cancelreservation.Response |
		certificatesigned.Response |
		changeavailability.Response |
		clearcache.Response |
		clearvariablemonitoring.Response |
		costupdated.Response |
		customerinformation.Response |
		datatransfer.Response |
		deletecertificate.Response |
		get15118evcertificate.Response |
		getbasereport.Response |
		getcertificatestatus.Response |
		getinstalledcertificateids.Response |
		getlocallistversion.Response |
		getlog.Response |
		getmonitoringreport.Response |
		getreport.Response |
		gettransactionstatus.Response |
		getvariables.Response |
		heartbeat.Response |
		installcertificate.Response |
		logstatusnotification.Response |
		metervalues.Response |
		notifycustomerinformation.Response |
		notifyevent.Response |
		notifymonitoringreport.Response |
		notifyreport.Response |
		requeststarttransaction.Response |
		requeststoptransaction.Response |
		reservationstatusupdate.Response |
		reservenow.Response |
		reset.Response |
		securityeventnotification.Response |
		sendlocallist.Response |
		setmonitoringbase.Response |
		setmonitoringlevel.Response |
		setnetworkprofile.Response |
		setvariablemonitoring.Response |
		setvariables.Response |
		signcertificate.Response |
		statusnotification.Response |
		transactionevent.Response |
		triggermessage.Response |
		unlockconnector.Response
}

// decoderFunc decodes payload into target if target points to one of the
// two messages of an Action. It returns false if it does not.
type decoderFunc func(target any, payload json.RawMessage) (bool, error)

// encoderFunc encodes value if it is one of the two messages of an Action.
// It returns false if it is not.
type encoderFunc func(value any) (json.RawMessage, bool, error)

// decodeTarget decodes payload into target, a pointer to a
// [RequestPayload] or a [ResponsePayload].
func decodeTarget(target any, payload json.RawMessage) error {
	for _, decode := range []decoderFunc{
		decodeAuthorize,
		decodeBootNotification,
		decodeCancelReservation,
		decodeCertificateSigned,
		decodeChangeAvailability,
		decodeClearCache,
		decodeClearVariableMonitoring,
		decodeCostUpdated,
		decodeCustomerInformation,
		decodeDataTransfer,
		decodeDeleteCertificate,
		decodeGet15118EVCertificate,
		decodeGetBaseReport,
		decodeGetCertificateStatus,
		decodeGetInstalledCertificateIds,
		decodeGetLocalListVersion,
		decodeGetLog,
		decodeGetMonitoringReport,
		decodeGetReport,
		decodeGetTransactionStatus,
		decodeGetVariables,
		decodeHeartbeat,
		decodeInstallCertificate,
		decodeLogStatusNotification,
		decodeMeterValues,
		decodeNotifyCustomerInformation,
		decodeNotifyEvent,
		decodeNotifyMonitoringReport,
		decodeNotifyReport,
		decodeRequestStartTransaction,
		decodeRequestStopTransaction,
		decodeReservationStatusUpdate,
		decodeReserveNow,
		decodeReset,
		decodeSecurityEventNotification,
		decodeSendLocalList,
		decodeSetMonitoringBase,
		decodeSetMonitoringLevel,
		decodeSetNetworkProfile,
		decodeSetVariableMonitoring,
		decodeSetVariables,
		decodeSignCertificate,
		decodeStatusNotification,
		decodeTransactionEvent,
		decodeTriggerMessage,
		decodeUnlockConnector,
	} {
		if handled, err := decode(target, payload); handled {
			return err
		}
	}

	return nil
}

// encodeValue encodes value, a [RequestPayload] or a [ResponsePayload].
func encodeValue(value any) (json.RawMessage, error) {
	for _, encode := range []encoderFunc{
		encodeAuthorize,
		encodeBootNotification,
		encodeCancelReservation,
		encodeCertificateSigned,
		encodeChangeAvailability,
		encodeClearCache,
		encodeClearVariableMonitoring,
		encodeCostUpdated,
		encodeCustomerInformation,
		encodeDataTransfer,
		encodeDeleteCertificate,
		encodeGet15118EVCertificate,
		encodeGetBaseReport,
		encodeGetCertificateStatus,
		encodeGetInstalledCertificateIds,
		encodeGetLocalListVersion,
		encodeGetLog,
		encodeGetMonitoringReport,
		encodeGetReport,
		encodeGetTransactionStatus,
		encodeGetVariables,
		encodeHeartbeat,
		encodeInstallCertificate,
		encodeLogStatusNotification,
		encodeMeterValues,
		encodeNotifyCustomerInformation,
		encodeNotifyEvent,
		encodeNotifyMonitoringReport,
		encodeNotifyReport,
		encodeRequestStartTransaction,
		encodeRequestStopTransaction,
		encodeReservationStatusUpdate,
		encodeReserveNow,
		encodeReset,
		encodeSecurityEventNotification,
		encodeSendLocalList,
		encodeSetMonitoringBase,
		encodeSetMonitoringLevel,
		encodeSetNetworkProfile,
		encodeSetVariableMonitoring,
		encodeSetVariables,
		encodeSignCertificate,
		encodeStatusNotification,
		encodeTransactionEvent,
		encodeTriggerMessage,
		encodeUnlockConnector,
	} {
		if data, handled, err := encode(value); handled {
			return data, err
		}
	}

	return nil, nil
}
