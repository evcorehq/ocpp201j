package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/authorize"
	"github.com/aasanchez/ocpp201messages/bootnotification"
	"github.com/aasanchez/ocpp201messages/clearcache"
	"github.com/aasanchez/ocpp201messages/clearvariablemonitoring"
	"github.com/aasanchez/ocpp201messages/customerinformation"
	"github.com/aasanchez/ocpp201messages/datatransfer"
	"github.com/aasanchez/ocpp201messages/getbasereport"
	"github.com/aasanchez/ocpp201messages/getlocallistversion"
	"github.com/aasanchez/ocpp201messages/getlog"
	"github.com/aasanchez/ocpp201messages/getmonitoringreport"
	"github.com/aasanchez/ocpp201messages/getreport"
	"github.com/aasanchez/ocpp201messages/getvariables"
	"github.com/aasanchez/ocpp201messages/heartbeat"
	"github.com/aasanchez/ocpp201messages/logstatusnotification"
	"github.com/aasanchez/ocpp201messages/notifycustomerinformation"
	"github.com/aasanchez/ocpp201messages/notifyevent"
	"github.com/aasanchez/ocpp201messages/notifymonitoringreport"
	"github.com/aasanchez/ocpp201messages/notifyreport"
	"github.com/aasanchez/ocpp201messages/reset"
	"github.com/aasanchez/ocpp201messages/sendlocallist"
	"github.com/aasanchez/ocpp201messages/setmonitoringbase"
	"github.com/aasanchez/ocpp201messages/setmonitoringlevel"
	"github.com/aasanchez/ocpp201messages/setnetworkprofile"
	"github.com/aasanchez/ocpp201messages/setvariablemonitoring"
	"github.com/aasanchez/ocpp201messages/setvariables"
	"github.com/aasanchez/ocpp201messages/statusnotification"
)

// RequestPayload is the set of OCPP 2.0.1 requests that [DecodeRequest]
// and [EncodeRequest] read and write: the Request of each Action, as the
// packages of github.com/aasanchez/ocpp201messages define it (Part 2,
// chapter 1). The Payload of a [Call] is the Request of its Action.
type RequestPayload interface {
	authorize.Request |
		bootnotification.Request |
		clearcache.Request |
		clearvariablemonitoring.Request |
		customerinformation.Request |
		datatransfer.Request |
		getbasereport.Request |
		getlocallistversion.Request |
		getlog.Request |
		getmonitoringreport.Request |
		getreport.Request |
		getvariables.Request |
		heartbeat.Request |
		logstatusnotification.Request |
		notifycustomerinformation.Request |
		notifyevent.Request |
		notifymonitoringreport.Request |
		notifyreport.Request |
		reset.Request |
		sendlocallist.Request |
		setmonitoringbase.Request |
		setmonitoringlevel.Request |
		setnetworkprofile.Request |
		setvariablemonitoring.Request |
		setvariables.Request |
		statusnotification.Request
}

// ResponsePayload is the set of OCPP 2.0.1 responses that [DecodeResponse]
// and [EncodeResponse] read and write: the Response of each Action. The
// Payload of a [CallResult] is the Response of the Action of the Call it
// answers.
type ResponsePayload interface {
	authorize.Response |
		bootnotification.Response |
		clearcache.Response |
		clearvariablemonitoring.Response |
		customerinformation.Response |
		datatransfer.Response |
		getbasereport.Response |
		getlocallistversion.Response |
		getlog.Response |
		getmonitoringreport.Response |
		getreport.Response |
		getvariables.Response |
		heartbeat.Response |
		logstatusnotification.Response |
		notifycustomerinformation.Response |
		notifyevent.Response |
		notifymonitoringreport.Response |
		notifyreport.Response |
		reset.Response |
		sendlocallist.Response |
		setmonitoringbase.Response |
		setmonitoringlevel.Response |
		setnetworkprofile.Response |
		setvariablemonitoring.Response |
		setvariables.Response |
		statusnotification.Response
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
		decodeClearCache,
		decodeClearVariableMonitoring,
		decodeCustomerInformation,
		decodeDataTransfer,
		decodeGetBaseReport,
		decodeGetLocalListVersion,
		decodeGetLog,
		decodeGetMonitoringReport,
		decodeGetReport,
		decodeGetVariables,
		decodeHeartbeat,
		decodeLogStatusNotification,
		decodeNotifyCustomerInformation,
		decodeNotifyEvent,
		decodeNotifyMonitoringReport,
		decodeNotifyReport,
		decodeReset,
		decodeSendLocalList,
		decodeSetMonitoringBase,
		decodeSetMonitoringLevel,
		decodeSetNetworkProfile,
		decodeSetVariableMonitoring,
		decodeSetVariables,
		decodeStatusNotification,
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
		encodeClearCache,
		encodeClearVariableMonitoring,
		encodeCustomerInformation,
		encodeDataTransfer,
		encodeGetBaseReport,
		encodeGetLocalListVersion,
		encodeGetLog,
		encodeGetMonitoringReport,
		encodeGetReport,
		encodeGetVariables,
		encodeHeartbeat,
		encodeLogStatusNotification,
		encodeNotifyCustomerInformation,
		encodeNotifyEvent,
		encodeNotifyMonitoringReport,
		encodeNotifyReport,
		encodeReset,
		encodeSendLocalList,
		encodeSetMonitoringBase,
		encodeSetMonitoringLevel,
		encodeSetNetworkProfile,
		encodeSetVariableMonitoring,
		encodeSetVariables,
		encodeStatusNotification,
	} {
		if data, handled, err := encode(value); handled {
			return data, err
		}
	}

	return nil, nil
}
