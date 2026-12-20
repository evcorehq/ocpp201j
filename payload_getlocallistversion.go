package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/getlocallistversion"
)

// Sections of GetLocalListVersionRequest and GetLocalListVersionResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionGetLocalListVersionRequest  = "Messages 1.23.1"
	sectionGetLocalListVersionResponse = "Messages 1.23.2"
)

// getLocalListVersionRequestJSON is the JSON form of GetLocalListVersionRequest
// (Messages 1.23.1).
type getLocalListVersionRequestJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// getLocalListVersionResponseJSON is the JSON form of
// GetLocalListVersionResponse (Messages 1.23.2).
type getLocalListVersionResponseJSON struct {
	VersionNumber int32          `json:"versionNumber"`
	CustomData    customDataJSON `json:"customData,omitempty"`
}

// decodeGetLocalListVersion decodes GetLocalListVersionRequest and
// GetLocalListVersionResponse.
func decodeGetLocalListVersion(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *getlocallistversion.Request:
		return true, decodeInto(
			target,
			payload,
			sectionGetLocalListVersionRequest,
			readGetLocalListVersionRequest,
			alwaysValid(getlocallistversion.NewRequest),
		)
	case *getlocallistversion.Response:
		return true, decodeInto(
			target,
			payload,
			sectionGetLocalListVersionResponse,
			readGetLocalListVersionResponse,
			alwaysValid(getlocallistversion.NewResponse),
		)
	default:
		return false, nil
	}
}

// readGetLocalListVersionRequest reads the fields of
// GetLocalListVersionRequest.
func readGetLocalListVersionRequest(
	obj *object,
) getlocallistversion.RequestFields {
	return getlocallistversion.RequestFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// readGetLocalListVersionResponse reads the fields of
// GetLocalListVersionResponse.
func readGetLocalListVersionResponse(
	obj *object,
) getlocallistversion.ResponseFields {
	return getlocallistversion.ResponseFields{
		VersionNumber: required(obj, "versionNumber", integer),
		CustomData:    optional(obj, "customData", customData),
	}
}

// encodeGetLocalListVersion encodes GetLocalListVersionRequest and
// GetLocalListVersionResponse.
func encodeGetLocalListVersion(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getlocallistversion.Request:
		return encodeMessage(
			sectionGetLocalListVersionRequest,
			fieldsGetLocalListVersionRequest(value),
			alwaysValid(getlocallistversion.NewRequest),
			formGetLocalListVersionRequest,
		)
	case getlocallistversion.Response:
		return encodeMessage(
			sectionGetLocalListVersionResponse,
			fieldsGetLocalListVersionResponse(value),
			alwaysValid(getlocallistversion.NewResponse),
			formGetLocalListVersionResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsGetLocalListVersionRequest returns the fields of value.
func fieldsGetLocalListVersionRequest(
	value getlocallistversion.Request,
) getlocallistversion.RequestFields {
	return getlocallistversion.RequestFields{
		CustomData: value.CustomData(),
	}
}

// fieldsGetLocalListVersionResponse returns the fields of value.
func fieldsGetLocalListVersionResponse(
	value getlocallistversion.Response,
) getlocallistversion.ResponseFields {
	return getlocallistversion.ResponseFields{
		VersionNumber: value.VersionNumber(),
		CustomData:    value.CustomData(),
	}
}

// formGetLocalListVersionRequest returns the JSON form of the fields of
// GetLocalListVersionRequest.
func formGetLocalListVersionRequest(
	fields getlocallistversion.RequestFields,
) getLocalListVersionRequestJSON {
	return getLocalListVersionRequestJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formGetLocalListVersionResponse returns the JSON form of the fields of
// GetLocalListVersionResponse.
func formGetLocalListVersionResponse(
	fields getlocallistversion.ResponseFields,
) getLocalListVersionResponseJSON {
	return getLocalListVersionResponseJSON{
		VersionNumber: integerNumber(fields.VersionNumber),
		CustomData:    optionalCustomData(fields.CustomData),
	}
}
