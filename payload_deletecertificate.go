package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/deletecertificate"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of DeleteCertificateRequest and DeleteCertificateResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionDeleteCertificateRequest  = "Messages 1.14.1"
	sectionDeleteCertificateResponse = "Messages 1.14.2"
)

// deleteCertificateRequestJSON is the JSON form of DeleteCertificateRequest
// (Messages 1.14.1).
type deleteCertificateRequestJSON struct {
	CertificateHashData certificateHashDataTypeJSON `json:"certificateHashData"`
	CustomData          customDataJSON              `json:"customData,omitempty"`
}

// deleteCertificateResponseJSON is the JSON form of DeleteCertificateResponse
// (Messages 1.14.2).
type deleteCertificateResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeDeleteCertificate decodes DeleteCertificateRequest and
// DeleteCertificateResponse.
func decodeDeleteCertificate(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *deletecertificate.Request:
		return true, decodeInto(
			target,
			payload,
			sectionDeleteCertificateRequest,
			readDeleteCertificateRequest,
			deletecertificate.NewRequest,
		)
	case *deletecertificate.Response:
		return true, decodeInto(
			target,
			payload,
			sectionDeleteCertificateResponse,
			readDeleteCertificateResponse,
			deletecertificate.NewResponse,
		)
	default:
		return false, nil
	}
}

// readDeleteCertificateRequest reads the fields of DeleteCertificateRequest.
func readDeleteCertificateRequest(obj *object) deletecertificate.RequestFields {
	return deletecertificate.RequestFields{
		CertificateHashData: required(
			obj,
			"certificateHashData",
			class(
				"CertificateHashDataType",
				"Datatypes 2.6",
				readCertificateHashDataType,
				types.NewCertificateHashDataType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readDeleteCertificateResponse reads the fields of DeleteCertificateResponse.
func readDeleteCertificateResponse(
	obj *object,
) deletecertificate.ResponseFields {
	return deletecertificate.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"DeleteCertificateStatusEnumType",
				types.ParseDeleteCertificateStatusEnumType,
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

// encodeDeleteCertificate encodes DeleteCertificateRequest and
// DeleteCertificateResponse.
func encodeDeleteCertificate(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case deletecertificate.Request:
		return encodeMessage(
			sectionDeleteCertificateRequest,
			fieldsDeleteCertificateRequest(value),
			deletecertificate.NewRequest,
			formDeleteCertificateRequest,
		)
	case deletecertificate.Response:
		return encodeMessage(
			sectionDeleteCertificateResponse,
			fieldsDeleteCertificateResponse(value),
			deletecertificate.NewResponse,
			formDeleteCertificateResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsDeleteCertificateRequest returns the fields of value.
func fieldsDeleteCertificateRequest(
	value deletecertificate.Request,
) deletecertificate.RequestFields {
	return deletecertificate.RequestFields{
		CertificateHashData: value.CertificateHashData(),
		CustomData:          value.CustomData(),
	}
}

// fieldsDeleteCertificateResponse returns the fields of value.
func fieldsDeleteCertificateResponse(
	value deletecertificate.Response,
) deletecertificate.ResponseFields {
	return deletecertificate.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formDeleteCertificateRequest returns the JSON form of the fields of
// DeleteCertificateRequest.
func formDeleteCertificateRequest(
	fields deletecertificate.RequestFields,
) deleteCertificateRequestJSON {
	return deleteCertificateRequestJSON{
		CertificateHashData: encodeCertificateHashDataType(
			fields.CertificateHashData,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formDeleteCertificateResponse returns the JSON form of the fields of
// DeleteCertificateResponse.
func formDeleteCertificateResponse(
	fields deletecertificate.ResponseFields,
) deleteCertificateResponseJSON {
	return deleteCertificateResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
