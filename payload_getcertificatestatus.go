package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/getcertificatestatus"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of GetCertificateStatusRequest and GetCertificateStatusResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionGetCertificateStatusRequest  = "Messages 1.18.1"
	sectionGetCertificateStatusResponse = "Messages 1.18.2"
)

// getCertificateStatusRequestJSON is the JSON form of
// GetCertificateStatusRequest (Messages 1.18.1).
type getCertificateStatusRequestJSON struct {
	OcspRequestData ocspRequestDataTypeJSON `json:"ocspRequestData"`
	CustomData      customDataJSON          `json:"customData,omitempty"`
}

// getCertificateStatusResponseJSON is the JSON form of
// GetCertificateStatusResponse (Messages 1.18.2).
type getCertificateStatusResponseJSON struct {
	Status     string              `json:"status"`
	OcspResult *string             `json:"ocspResult,omitempty"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeGetCertificateStatus decodes GetCertificateStatusRequest and
// GetCertificateStatusResponse.
func decodeGetCertificateStatus(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *getcertificatestatus.Request:
		return true, decodeInto(
			target,
			payload,
			sectionGetCertificateStatusRequest,
			readGetCertificateStatusRequest,
			getcertificatestatus.NewRequest,
		)
	case *getcertificatestatus.Response:
		return true, decodeInto(
			target,
			payload,
			sectionGetCertificateStatusResponse,
			readGetCertificateStatusResponse,
			getcertificatestatus.NewResponse,
		)
	default:
		return false, nil
	}
}

// readGetCertificateStatusRequest reads the fields of
// GetCertificateStatusRequest.
func readGetCertificateStatusRequest(
	obj *object,
) getcertificatestatus.RequestFields {
	return getcertificatestatus.RequestFields{
		OcspRequestData: required(
			obj,
			"ocspRequestData",
			class(
				"OCSPRequestDataType",
				"Datatypes 2.36",
				readOCSPRequestDataType,
				types.NewOCSPRequestDataType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readGetCertificateStatusResponse reads the fields of
// GetCertificateStatusResponse.
func readGetCertificateStatusResponse(
	obj *object,
) getcertificatestatus.ResponseFields {
	return getcertificatestatus.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"GetCertificateStatusEnumType",
				types.ParseGetCertificateStatusEnumType,
			),
		),
		OcspResult: optional(obj, "ocspResult", string5500()),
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

// encodeGetCertificateStatus encodes GetCertificateStatusRequest and
// GetCertificateStatusResponse.
func encodeGetCertificateStatus(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getcertificatestatus.Request:
		return encodeMessage(
			sectionGetCertificateStatusRequest,
			fieldsGetCertificateStatusRequest(value),
			getcertificatestatus.NewRequest,
			formGetCertificateStatusRequest,
		)
	case getcertificatestatus.Response:
		return encodeMessage(
			sectionGetCertificateStatusResponse,
			fieldsGetCertificateStatusResponse(value),
			getcertificatestatus.NewResponse,
			formGetCertificateStatusResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsGetCertificateStatusRequest returns the fields of value.
func fieldsGetCertificateStatusRequest(
	value getcertificatestatus.Request,
) getcertificatestatus.RequestFields {
	return getcertificatestatus.RequestFields{
		OcspRequestData: value.OcspRequestData(),
		CustomData:      value.CustomData(),
	}
}

// fieldsGetCertificateStatusResponse returns the fields of value.
func fieldsGetCertificateStatusResponse(
	value getcertificatestatus.Response,
) getcertificatestatus.ResponseFields {
	return getcertificatestatus.ResponseFields{
		Status:     value.Status(),
		OcspResult: value.OcspResult(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formGetCertificateStatusRequest returns the JSON form of the fields of
// GetCertificateStatusRequest.
func formGetCertificateStatusRequest(
	fields getcertificatestatus.RequestFields,
) getCertificateStatusRequestJSON {
	return getCertificateStatusRequestJSON{
		OcspRequestData: encodeOCSPRequestDataType(fields.OcspRequestData),
		CustomData:      optionalCustomData(fields.CustomData),
	}
}

// formGetCertificateStatusResponse returns the JSON form of the fields of
// GetCertificateStatusResponse.
func formGetCertificateStatusResponse(
	fields getcertificatestatus.ResponseFields,
) getCertificateStatusResponseJSON {
	return getCertificateStatusResponseJSON{
		Status:     enum(fields.Status),
		OcspResult: optionalText(fields.OcspResult),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
