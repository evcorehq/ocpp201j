package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/unpublishfirmware"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of UnpublishFirmwareRequest and UnpublishFirmwareResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionUnpublishFirmwareRequest  = "Messages 1.63.1"
	sectionUnpublishFirmwareResponse = "Messages 1.63.2"
)

// unpublishFirmwareRequestJSON is the JSON form of UnpublishFirmwareRequest
// (Messages 1.63.1).
type unpublishFirmwareRequestJSON struct {
	Checksum   string         `json:"checksum"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// unpublishFirmwareResponseJSON is the JSON form of UnpublishFirmwareResponse
// (Messages 1.63.2).
type unpublishFirmwareResponseJSON struct {
	Status     string         `json:"status"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeUnpublishFirmware decodes UnpublishFirmwareRequest and
// UnpublishFirmwareResponse.
func decodeUnpublishFirmware(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *unpublishfirmware.Request:
		return true, decodeInto(
			target,
			payload,
			sectionUnpublishFirmwareRequest,
			readUnpublishFirmwareRequest,
			alwaysValid(unpublishfirmware.NewRequest),
		)
	case *unpublishfirmware.Response:
		return true, decodeInto(
			target,
			payload,
			sectionUnpublishFirmwareResponse,
			readUnpublishFirmwareResponse,
			unpublishfirmware.NewResponse,
		)
	default:
		return false, nil
	}
}

// readUnpublishFirmwareRequest reads the fields of UnpublishFirmwareRequest.
func readUnpublishFirmwareRequest(obj *object) unpublishfirmware.RequestFields {
	return unpublishfirmware.RequestFields{
		Checksum:   required(obj, "checksum", identifierString32()),
		CustomData: optional(obj, "customData", customData),
	}
}

// readUnpublishFirmwareResponse reads the fields of UnpublishFirmwareResponse.
func readUnpublishFirmwareResponse(
	obj *object,
) unpublishfirmware.ResponseFields {
	return unpublishfirmware.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"UnpublishFirmwareStatusEnumType",
				types.ParseUnpublishFirmwareStatusEnumType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeUnpublishFirmware encodes UnpublishFirmwareRequest and
// UnpublishFirmwareResponse.
func encodeUnpublishFirmware(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case unpublishfirmware.Request:
		return encodeMessage(
			sectionUnpublishFirmwareRequest,
			fieldsUnpublishFirmwareRequest(value),
			alwaysValid(unpublishfirmware.NewRequest),
			formUnpublishFirmwareRequest,
		)
	case unpublishfirmware.Response:
		return encodeMessage(
			sectionUnpublishFirmwareResponse,
			fieldsUnpublishFirmwareResponse(value),
			unpublishfirmware.NewResponse,
			formUnpublishFirmwareResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsUnpublishFirmwareRequest returns the fields of value.
func fieldsUnpublishFirmwareRequest(
	value unpublishfirmware.Request,
) unpublishfirmware.RequestFields {
	return unpublishfirmware.RequestFields{
		Checksum:   value.Checksum(),
		CustomData: value.CustomData(),
	}
}

// fieldsUnpublishFirmwareResponse returns the fields of value.
func fieldsUnpublishFirmwareResponse(
	value unpublishfirmware.Response,
) unpublishfirmware.ResponseFields {
	return unpublishfirmware.ResponseFields{
		Status:     value.Status(),
		CustomData: value.CustomData(),
	}
}

// formUnpublishFirmwareRequest returns the JSON form of the fields of
// UnpublishFirmwareRequest.
func formUnpublishFirmwareRequest(
	fields unpublishfirmware.RequestFields,
) unpublishFirmwareRequestJSON {
	return unpublishFirmwareRequestJSON{
		Checksum:   text(fields.Checksum),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formUnpublishFirmwareResponse returns the JSON form of the fields of
// UnpublishFirmwareResponse.
func formUnpublishFirmwareResponse(
	fields unpublishfirmware.ResponseFields,
) unpublishFirmwareResponseJSON {
	return unpublishFirmwareResponseJSON{
		Status:     enum(fields.Status),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
