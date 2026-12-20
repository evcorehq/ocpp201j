package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/authorize"
	"github.com/aasanchez/ocpp201messages/bootnotification"
	"github.com/aasanchez/ocpp201messages/clearcache"
	"github.com/aasanchez/ocpp201messages/datatransfer"
	"github.com/aasanchez/ocpp201messages/getlocallistversion"
	"github.com/aasanchez/ocpp201messages/heartbeat"
	"github.com/aasanchez/ocpp201messages/sendlocallist"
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
		datatransfer.Request |
		getlocallistversion.Request |
		heartbeat.Request |
		sendlocallist.Request |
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
		datatransfer.Response |
		getlocallistversion.Response |
		heartbeat.Response |
		sendlocallist.Response |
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
		decodeDataTransfer,
		decodeGetLocalListVersion,
		decodeHeartbeat,
		decodeSendLocalList,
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
		encodeDataTransfer,
		encodeGetLocalListVersion,
		encodeHeartbeat,
		encodeSendLocalList,
		encodeStatusNotification,
	} {
		if data, handled, err := encode(value); handled {
			return data, err
		}
	}

	return nil, nil
}
