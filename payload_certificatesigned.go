package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/certificatesigned"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of CertificateSignedRequest and CertificateSignedResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionCertificateSignedRequest  = "Messages 1.4.1"
	sectionCertificateSignedResponse = "Messages 1.4.2"
)

// certificateSignedRequestJSON is the JSON form of CertificateSignedRequest
// (Messages 1.4.1).
type certificateSignedRequestJSON struct {
	CertificateChain string         `json:"certificateChain"`
	CertificateType  *string        `json:"certificateType,omitempty"`
	CustomData       customDataJSON `json:"customData,omitempty"`
}

// certificateSignedResponseJSON is the JSON form of CertificateSignedResponse
// (Messages 1.4.2).
type certificateSignedResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeCertificateSigned decodes CertificateSignedRequest and
// CertificateSignedResponse.
func decodeCertificateSigned(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *certificatesigned.Request:
		return true, decodeInto(
			target,
			payload,
			sectionCertificateSignedRequest,
			readCertificateSignedRequest,
			certificatesigned.NewRequest,
		)
	case *certificatesigned.Response:
		return true, decodeInto(
			target,
			payload,
			sectionCertificateSignedResponse,
			readCertificateSignedResponse,
			certificatesigned.NewResponse,
		)
	default:
		return false, nil
	}
}

// readCertificateSignedRequest reads the fields of CertificateSignedRequest.
func readCertificateSignedRequest(obj *object) certificatesigned.RequestFields {
	return certificatesigned.RequestFields{
		CertificateChain: required(obj, "certificateChain", string10000()),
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

// readCertificateSignedResponse reads the fields of CertificateSignedResponse.
func readCertificateSignedResponse(
	obj *object,
) certificatesigned.ResponseFields {
	return certificatesigned.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"CertificateSignedStatusEnumType",
				types.ParseCertificateSignedStatusEnumType,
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

// encodeCertificateSigned encodes CertificateSignedRequest and
// CertificateSignedResponse.
func encodeCertificateSigned(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case certificatesigned.Request:
		return encodeMessage(
			sectionCertificateSignedRequest,
			fieldsCertificateSignedRequest(value),
			certificatesigned.NewRequest,
			formCertificateSignedRequest,
		)
	case certificatesigned.Response:
		return encodeMessage(
			sectionCertificateSignedResponse,
			fieldsCertificateSignedResponse(value),
			certificatesigned.NewResponse,
			formCertificateSignedResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsCertificateSignedRequest returns the fields of value.
func fieldsCertificateSignedRequest(
	value certificatesigned.Request,
) certificatesigned.RequestFields {
	return certificatesigned.RequestFields{
		CertificateChain: value.CertificateChain(),
		CertificateType:  value.CertificateType(),
		CustomData:       value.CustomData(),
	}
}

// fieldsCertificateSignedResponse returns the fields of value.
func fieldsCertificateSignedResponse(
	value certificatesigned.Response,
) certificatesigned.ResponseFields {
	return certificatesigned.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formCertificateSignedRequest returns the JSON form of the fields of
// CertificateSignedRequest.
func formCertificateSignedRequest(
	fields certificatesigned.RequestFields,
) certificateSignedRequestJSON {
	return certificateSignedRequestJSON{
		CertificateChain: text(fields.CertificateChain),
		CertificateType:  optionalEnum(fields.CertificateType),
		CustomData:       optionalCustomData(fields.CustomData),
	}
}

// formCertificateSignedResponse returns the JSON form of the fields of
// CertificateSignedResponse.
func formCertificateSignedResponse(
	fields certificatesigned.ResponseFields,
) certificateSignedResponseJSON {
	return certificateSignedResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
