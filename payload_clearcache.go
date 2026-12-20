package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/clearcache"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of ClearCacheRequest and ClearCacheResponse in OCPP 2.0.1 Part 2.
const (
	sectionClearCacheRequest  = "Messages 1.6.1"
	sectionClearCacheResponse = "Messages 1.6.2"
)

// clearCacheRequestJSON is the JSON form of ClearCacheRequest (Messages 1.6.1).
type clearCacheRequestJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// clearCacheResponseJSON is the JSON form of ClearCacheResponse (Messages
// 1.6.2).
type clearCacheResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeClearCache decodes ClearCacheRequest and ClearCacheResponse.
func decodeClearCache(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *clearcache.Request:
		return true, decodeInto(
			target,
			payload,
			sectionClearCacheRequest,
			readClearCacheRequest,
			alwaysValid(clearcache.NewRequest),
		)
	case *clearcache.Response:
		return true, decodeInto(
			target,
			payload,
			sectionClearCacheResponse,
			readClearCacheResponse,
			clearcache.NewResponse,
		)
	default:
		return false, nil
	}
}

// readClearCacheRequest reads the fields of ClearCacheRequest.
func readClearCacheRequest(obj *object) clearcache.RequestFields {
	return clearcache.RequestFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// readClearCacheResponse reads the fields of ClearCacheResponse.
func readClearCacheResponse(obj *object) clearcache.ResponseFields {
	return clearcache.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"ClearCacheStatusEnumType",
				types.ParseClearCacheStatusEnumType,
			),
		),
		StatusInfo: optional(
			obj,
			"statusInfo",
			class(
				"StatusInfoType",
				"Datatypes 2.47",
				readStatusInfoType,
				alwaysValid(types.NewStatusInfoType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeClearCache encodes ClearCacheRequest and ClearCacheResponse.
func encodeClearCache(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case clearcache.Request:
		return encodeMessage(
			sectionClearCacheRequest,
			fieldsClearCacheRequest(value),
			alwaysValid(clearcache.NewRequest),
			formClearCacheRequest,
		)
	case clearcache.Response:
		return encodeMessage(
			sectionClearCacheResponse,
			fieldsClearCacheResponse(value),
			clearcache.NewResponse,
			formClearCacheResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsClearCacheRequest returns the fields of value.
func fieldsClearCacheRequest(
	value clearcache.Request,
) clearcache.RequestFields {
	return clearcache.RequestFields{
		CustomData: value.CustomData(),
	}
}

// fieldsClearCacheResponse returns the fields of value.
func fieldsClearCacheResponse(
	value clearcache.Response,
) clearcache.ResponseFields {
	return clearcache.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formClearCacheRequest returns the JSON form of the fields of
// ClearCacheRequest.
func formClearCacheRequest(
	fields clearcache.RequestFields,
) clearCacheRequestJSON {
	return clearCacheRequestJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formClearCacheResponse returns the JSON form of the fields of
// ClearCacheResponse.
func formClearCacheResponse(
	fields clearcache.ResponseFields,
) clearCacheResponseJSON {
	return clearCacheResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
