package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/signcertificate"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of SignCertificateRequest and SignCertificateResponse in OCPP 2.0.1
// Part 2.
const (
	sectionSignCertificateRequest  = "Messages 1.58.1"
	sectionSignCertificateResponse = "Messages 1.58.2"
)

// signCertificateRequestJSON is the JSON form of SignCertificateRequest
// (Messages 1.58.1).
type signCertificateRequestJSON struct {
	Csr             string         `json:"csr"`
	CertificateType *string        `json:"certificateType,omitempty"`
	CustomData      customDataJSON `json:"customData,omitempty"`
}

// signCertificateResponseJSON is the JSON form of SignCertificateResponse
// (Messages 1.58.2).
type signCertificateResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeSignCertificate decodes SignCertificateRequest and
// SignCertificateResponse.
func decodeSignCertificate(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *signcertificate.Request:
		return true, decodeInto(
			target,
			payload,
			sectionSignCertificateRequest,
			readSignCertificateRequest,
			signcertificate.NewRequest,
		)
	case *signcertificate.Response:
		return true, decodeInto(
			target,
			payload,
			sectionSignCertificateResponse,
			readSignCertificateResponse,
			signcertificate.NewResponse,
		)
	default:
		return false, nil
	}
}

// readSignCertificateRequest reads the fields of SignCertificateRequest.
func readSignCertificateRequest(obj *object) signcertificate.RequestFields {
	return signcertificate.RequestFields{
		Csr: required(obj, "csr", string5500()),
		CertificateType: optional(
			obj,
			"certificateType",
			fromText(
				"CertificateSigningUseEnumType",
				types.ParseCertificateSigningUseEnumType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readSignCertificateResponse reads the fields of SignCertificateResponse.
func readSignCertificateResponse(obj *object) signcertificate.ResponseFields {
	return signcertificate.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText("GenericStatusEnumType", types.ParseGenericStatusEnumType),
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

// encodeSignCertificate encodes SignCertificateRequest and
// SignCertificateResponse.
func encodeSignCertificate(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case signcertificate.Request:
		return encodeMessage(
			sectionSignCertificateRequest,
			fieldsSignCertificateRequest(value),
			signcertificate.NewRequest,
			formSignCertificateRequest,
		)
	case signcertificate.Response:
		return encodeMessage(
			sectionSignCertificateResponse,
			fieldsSignCertificateResponse(value),
			signcertificate.NewResponse,
			formSignCertificateResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsSignCertificateRequest returns the fields of value.
func fieldsSignCertificateRequest(
	value signcertificate.Request,
) signcertificate.RequestFields {
	return signcertificate.RequestFields{
		Csr:             value.Csr(),
		CertificateType: value.CertificateType(),
		CustomData:      value.CustomData(),
	}
}

// fieldsSignCertificateResponse returns the fields of value.
func fieldsSignCertificateResponse(
	value signcertificate.Response,
) signcertificate.ResponseFields {
	return signcertificate.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formSignCertificateRequest returns the JSON form of the fields of
// SignCertificateRequest.
func formSignCertificateRequest(
	fields signcertificate.RequestFields,
) signCertificateRequestJSON {
	return signCertificateRequestJSON{
		Csr:             text(fields.Csr),
		CertificateType: optionalEnum(fields.CertificateType),
		CustomData:      optionalCustomData(fields.CustomData),
	}
}

// formSignCertificateResponse returns the JSON form of the fields of
// SignCertificateResponse.
func formSignCertificateResponse(
	fields signcertificate.ResponseFields,
) signCertificateResponseJSON {
	return signCertificateResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
