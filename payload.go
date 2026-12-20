package ocpp201j

import (
	"encoding/json"

	"github.com/evcorehq/ocpp201messages/authorize"
	"github.com/evcorehq/ocpp201messages/bootnotification"
	"github.com/evcorehq/ocpp201messages/cancelreservation"
	"github.com/evcorehq/ocpp201messages/certificatesigned"
	"github.com/evcorehq/ocpp201messages/changeavailability"
	"github.com/evcorehq/ocpp201messages/clearcache"
	"github.com/evcorehq/ocpp201messages/clearchargingprofile"
	"github.com/evcorehq/ocpp201messages/cleardisplaymessage"
	"github.com/evcorehq/ocpp201messages/clearedcharginglimit"
	"github.com/evcorehq/ocpp201messages/clearvariablemonitoring"
	"github.com/evcorehq/ocpp201messages/costupdated"
	"github.com/evcorehq/ocpp201messages/customerinformation"
	"github.com/evcorehq/ocpp201messages/datatransfer"
	"github.com/evcorehq/ocpp201messages/deletecertificate"
	"github.com/evcorehq/ocpp201messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp201messages/get15118evcertificate"
	"github.com/evcorehq/ocpp201messages/getbasereport"
	"github.com/evcorehq/ocpp201messages/getcertificatestatus"
	"github.com/evcorehq/ocpp201messages/getchargingprofiles"
	"github.com/evcorehq/ocpp201messages/getcompositeschedule"
	"github.com/evcorehq/ocpp201messages/getdisplaymessages"
	"github.com/evcorehq/ocpp201messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp201messages/getlocallistversion"
	"github.com/evcorehq/ocpp201messages/getlog"
	"github.com/evcorehq/ocpp201messages/getmonitoringreport"
	"github.com/evcorehq/ocpp201messages/getreport"
	"github.com/evcorehq/ocpp201messages/gettransactionstatus"
	"github.com/evcorehq/ocpp201messages/getvariables"
	"github.com/evcorehq/ocpp201messages/heartbeat"
	"github.com/evcorehq/ocpp201messages/installcertificate"
	"github.com/evcorehq/ocpp201messages/logstatusnotification"
	"github.com/evcorehq/ocpp201messages/metervalues"
	"github.com/evcorehq/ocpp201messages/notifycharginglimit"
	"github.com/evcorehq/ocpp201messages/notifycustomerinformation"
	"github.com/evcorehq/ocpp201messages/notifydisplaymessages"
	"github.com/evcorehq/ocpp201messages/notifyevchargingneeds"
	"github.com/evcorehq/ocpp201messages/notifyevchargingschedule"
	"github.com/evcorehq/ocpp201messages/notifyevent"
	"github.com/evcorehq/ocpp201messages/notifymonitoringreport"
	"github.com/evcorehq/ocpp201messages/notifyreport"
	"github.com/evcorehq/ocpp201messages/publishfirmware"
	"github.com/evcorehq/ocpp201messages/publishfirmwarestatusnotification"
	"github.com/evcorehq/ocpp201messages/reportchargingprofiles"
	"github.com/evcorehq/ocpp201messages/requeststarttransaction"
	"github.com/evcorehq/ocpp201messages/requeststoptransaction"
	"github.com/evcorehq/ocpp201messages/reservationstatusupdate"
	"github.com/evcorehq/ocpp201messages/reservenow"
	"github.com/evcorehq/ocpp201messages/reset"
	"github.com/evcorehq/ocpp201messages/securityeventnotification"
	"github.com/evcorehq/ocpp201messages/sendlocallist"
	"github.com/evcorehq/ocpp201messages/setchargingprofile"
	"github.com/evcorehq/ocpp201messages/setdisplaymessage"
	"github.com/evcorehq/ocpp201messages/setmonitoringbase"
	"github.com/evcorehq/ocpp201messages/setmonitoringlevel"
	"github.com/evcorehq/ocpp201messages/setnetworkprofile"
	"github.com/evcorehq/ocpp201messages/setvariablemonitoring"
	"github.com/evcorehq/ocpp201messages/setvariables"
	"github.com/evcorehq/ocpp201messages/signcertificate"
	"github.com/evcorehq/ocpp201messages/statusnotification"
	"github.com/evcorehq/ocpp201messages/transactionevent"
	"github.com/evcorehq/ocpp201messages/triggermessage"
	"github.com/evcorehq/ocpp201messages/unlockconnector"
	"github.com/evcorehq/ocpp201messages/unpublishfirmware"
	"github.com/evcorehq/ocpp201messages/updatefirmware"
)

// RequestPayload is the set of OCPP 2.0.1 requests that [DecodeRequest]
// and [EncodeRequest] read and write: the Request of each Action, as the
// packages of github.com/evcorehq/ocpp201messages define it (Part 2,
// chapter 1). The Payload of a [Call] is the Request of its Action.
type RequestPayload interface {
	authorize.Request |
		bootnotification.Request |
		cancelreservation.Request |
		certificatesigned.Request |
		changeavailability.Request |
		clearcache.Request |
		clearchargingprofile.Request |
		cleardisplaymessage.Request |
		clearedcharginglimit.Request |
		clearvariablemonitoring.Request |
		costupdated.Request |
		customerinformation.Request |
		datatransfer.Request |
		deletecertificate.Request |
		firmwarestatusnotification.Request |
		get15118evcertificate.Request |
		getbasereport.Request |
		getcertificatestatus.Request |
		getchargingprofiles.Request |
		getcompositeschedule.Request |
		getdisplaymessages.Request |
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
		notifycharginglimit.Request |
		notifycustomerinformation.Request |
		notifydisplaymessages.Request |
		notifyevchargingneeds.Request |
		notifyevchargingschedule.Request |
		notifyevent.Request |
		notifymonitoringreport.Request |
		notifyreport.Request |
		publishfirmware.Request |
		publishfirmwarestatusnotification.Request |
		reportchargingprofiles.Request |
		requeststarttransaction.Request |
		requeststoptransaction.Request |
		reservationstatusupdate.Request |
		reservenow.Request |
		reset.Request |
		securityeventnotification.Request |
		sendlocallist.Request |
		setchargingprofile.Request |
		setdisplaymessage.Request |
		setmonitoringbase.Request |
		setmonitoringlevel.Request |
		setnetworkprofile.Request |
		setvariablemonitoring.Request |
		setvariables.Request |
		signcertificate.Request |
		statusnotification.Request |
		transactionevent.Request |
		triggermessage.Request |
		unlockconnector.Request |
		unpublishfirmware.Request |
		updatefirmware.Request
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
		clearchargingprofile.Response |
		cleardisplaymessage.Response |
		clearedcharginglimit.Response |
		clearvariablemonitoring.Response |
		costupdated.Response |
		customerinformation.Response |
		datatransfer.Response |
		deletecertificate.Response |
		firmwarestatusnotification.Response |
		get15118evcertificate.Response |
		getbasereport.Response |
		getcertificatestatus.Response |
		getchargingprofiles.Response |
		getcompositeschedule.Response |
		getdisplaymessages.Response |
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
		notifycharginglimit.Response |
		notifycustomerinformation.Response |
		notifydisplaymessages.Response |
		notifyevchargingneeds.Response |
		notifyevchargingschedule.Response |
		notifyevent.Response |
		notifymonitoringreport.Response |
		notifyreport.Response |
		publishfirmware.Response |
		publishfirmwarestatusnotification.Response |
		reportchargingprofiles.Response |
		requeststarttransaction.Response |
		requeststoptransaction.Response |
		reservationstatusupdate.Response |
		reservenow.Response |
		reset.Response |
		securityeventnotification.Response |
		sendlocallist.Response |
		setchargingprofile.Response |
		setdisplaymessage.Response |
		setmonitoringbase.Response |
		setmonitoringlevel.Response |
		setnetworkprofile.Response |
		setvariablemonitoring.Response |
		setvariables.Response |
		signcertificate.Response |
		statusnotification.Response |
		transactionevent.Response |
		triggermessage.Response |
		unlockconnector.Response |
		unpublishfirmware.Response |
		updatefirmware.Response
}

// decoderFunc decodes payload into target if target points to one of the
// two messages of an Action. It returns false if it does not.
type decoderFunc func(target any, payload json.RawMessage) (bool, error)

// encoderFunc encodes value if it is one of the two messages of an Action.
// It returns false if it is not.
type encoderFunc func(value any) (json.RawMessage, bool, error)

// decodeTarget decodes payload into target, a pointer to a
// [RequestPayload] or a [ResponsePayload].
//
//nolint:funlen // The list has one decoder for each message.
func decodeTarget(target any, payload json.RawMessage) error {
	for _, decode := range []decoderFunc{
		decodeAuthorize,
		decodeBootNotification,
		decodeCancelReservation,
		decodeCertificateSigned,
		decodeChangeAvailability,
		decodeClearCache,
		decodeClearChargingProfile,
		decodeClearDisplayMessage,
		decodeClearVariableMonitoring,
		decodeClearedChargingLimit,
		decodeCostUpdated,
		decodeCustomerInformation,
		decodeDataTransfer,
		decodeDeleteCertificate,
		decodeFirmwareStatusNotification,
		decodeGet15118EVCertificate,
		decodeGetBaseReport,
		decodeGetCertificateStatus,
		decodeGetChargingProfiles,
		decodeGetCompositeSchedule,
		decodeGetDisplayMessages,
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
		decodeNotifyChargingLimit,
		decodeNotifyCustomerInformation,
		decodeNotifyDisplayMessages,
		decodeNotifyEVChargingNeeds,
		decodeNotifyEVChargingSchedule,
		decodeNotifyEvent,
		decodeNotifyMonitoringReport,
		decodeNotifyReport,
		decodePublishFirmware,
		decodePublishFirmwareStatusNotification,
		decodeReportChargingProfiles,
		decodeRequestStartTransaction,
		decodeRequestStopTransaction,
		decodeReservationStatusUpdate,
		decodeReserveNow,
		decodeReset,
		decodeSecurityEventNotification,
		decodeSendLocalList,
		decodeSetChargingProfile,
		decodeSetDisplayMessage,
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
		decodeUnpublishFirmware,
		decodeUpdateFirmware,
	} {
		if handled, err := decode(target, payload); handled {
			return err
		}
	}

	return nil
}

// encodeValue encodes value, a [RequestPayload] or a [ResponsePayload].
//
//nolint:funlen // The list has one encoder for each message.
func encodeValue(value any) (json.RawMessage, error) {
	for _, encode := range []encoderFunc{
		encodeAuthorize,
		encodeBootNotification,
		encodeCancelReservation,
		encodeCertificateSigned,
		encodeChangeAvailability,
		encodeClearCache,
		encodeClearChargingProfile,
		encodeClearDisplayMessage,
		encodeClearVariableMonitoring,
		encodeClearedChargingLimit,
		encodeCostUpdated,
		encodeCustomerInformation,
		encodeDataTransfer,
		encodeDeleteCertificate,
		encodeFirmwareStatusNotification,
		encodeGet15118EVCertificate,
		encodeGetBaseReport,
		encodeGetCertificateStatus,
		encodeGetChargingProfiles,
		encodeGetCompositeSchedule,
		encodeGetDisplayMessages,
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
		encodeNotifyChargingLimit,
		encodeNotifyCustomerInformation,
		encodeNotifyDisplayMessages,
		encodeNotifyEVChargingNeeds,
		encodeNotifyEVChargingSchedule,
		encodeNotifyEvent,
		encodeNotifyMonitoringReport,
		encodeNotifyReport,
		encodePublishFirmware,
		encodePublishFirmwareStatusNotification,
		encodeReportChargingProfiles,
		encodeRequestStartTransaction,
		encodeRequestStopTransaction,
		encodeReservationStatusUpdate,
		encodeReserveNow,
		encodeReset,
		encodeSecurityEventNotification,
		encodeSendLocalList,
		encodeSetChargingProfile,
		encodeSetDisplayMessage,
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
		encodeUnpublishFirmware,
		encodeUpdateFirmware,
	} {
		if data, handled, err := encode(value); handled {
			return data, err
		}
	}

	return nil, nil
}
