package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/installcertificate"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of InstallCertificateRequest and InstallCertificateResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionInstallCertificateRequest  = "Messages 1.30.1"
	sectionInstallCertificateResponse = "Messages 1.30.2"
)

// installCertificateRequestJSON is the JSON form of InstallCertificateRequest
// (Messages 1.30.1).
type installCertificateRequestJSON struct {
	CertificateType string         `json:"certificateType"`
	Certificate     string         `json:"certificate"`
	CustomData      customDataJSON `json:"customData,omitempty"`
}

// installCertificateResponseJSON is the JSON form of InstallCertificateResponse
// (Messages 1.30.2).
type installCertificateResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeInstallCertificate decodes InstallCertificateRequest and
// InstallCertificateResponse.
func decodeInstallCertificate(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *installcertificate.Request:
		return true, decodeInto(
			target,
			payload,
			sectionInstallCertificateRequest,
			readInstallCertificateRequest,
			installcertificate.NewRequest,
		)
	case *installcertificate.Response:
		return true, decodeInto(
			target,
			payload,
			sectionInstallCertificateResponse,
			readInstallCertificateResponse,
			installcertificate.NewResponse,
		)
	default:
		return false, nil
	}
}

// readInstallCertificateRequest reads the fields of InstallCertificateRequest.
func readInstallCertificateRequest(
	obj *object,
) installcertificate.RequestFields {
	return installcertificate.RequestFields{
		CertificateType: required(
			obj,
			"certificateType",
			fromText(
				"InstallCertificateUseEnumType",
				types.ParseInstallCertificateUseEnumType,
			),
		),
		Certificate: required(obj, "certificate", string5500()),
		CustomData:  optional(obj, "customData", customData),
	}
}

// readInstallCertificateResponse reads the fields of
// InstallCertificateResponse.
func readInstallCertificateResponse(
	obj *object,
) installcertificate.ResponseFields {
	return installcertificate.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"InstallCertificateStatusEnumType",
				types.ParseInstallCertificateStatusEnumType,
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

// encodeInstallCertificate encodes InstallCertificateRequest and
// InstallCertificateResponse.
func encodeInstallCertificate(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case installcertificate.Request:
		return encodeMessage(
			sectionInstallCertificateRequest,
			fieldsInstallCertificateRequest(value),
			installcertificate.NewRequest,
			formInstallCertificateRequest,
		)
	case installcertificate.Response:
		return encodeMessage(
			sectionInstallCertificateResponse,
			fieldsInstallCertificateResponse(value),
			installcertificate.NewResponse,
			formInstallCertificateResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsInstallCertificateRequest returns the fields of value.
func fieldsInstallCertificateRequest(
	value installcertificate.Request,
) installcertificate.RequestFields {
	return installcertificate.RequestFields{
		CertificateType: value.CertificateType(),
		Certificate:     value.Certificate(),
		CustomData:      value.CustomData(),
	}
}

// fieldsInstallCertificateResponse returns the fields of value.
func fieldsInstallCertificateResponse(
	value installcertificate.Response,
) installcertificate.ResponseFields {
	return installcertificate.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formInstallCertificateRequest returns the JSON form of the fields of
// InstallCertificateRequest.
func formInstallCertificateRequest(
	fields installcertificate.RequestFields,
) installCertificateRequestJSON {
	return installCertificateRequestJSON{
		CertificateType: enum(fields.CertificateType),
		Certificate:     text(fields.Certificate),
		CustomData:      optionalCustomData(fields.CustomData),
	}
}

// formInstallCertificateResponse returns the JSON form of the fields of
// InstallCertificateResponse.
func formInstallCertificateResponse(
	fields installcertificate.ResponseFields,
) installCertificateResponseJSON {
	return installCertificateResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
