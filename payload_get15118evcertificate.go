package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/get15118evcertificate"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of Get15118EVCertificateRequest and Get15118EVCertificateResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionGet15118EVCertificateRequest  = "Messages 1.16.1"
	sectionGet15118EVCertificateResponse = "Messages 1.16.2"
)

// get15118EVCertificateRequestJSON is the JSON form of
// Get15118EVCertificateRequest (Messages 1.16.1).
type get15118EVCertificateRequestJSON struct {
	Iso15118SchemaVersion string         `json:"iso15118SchemaVersion"`
	Action                string         `json:"action"`
	ExiRequest            string         `json:"exiRequest"`
	CustomData            customDataJSON `json:"customData,omitempty"`
}

// get15118EVCertificateResponseJSON is the JSON form of
// Get15118EVCertificateResponse (Messages 1.16.2).
type get15118EVCertificateResponseJSON struct {
	Status      string              `json:"status"`
	ExiResponse string              `json:"exiResponse"`
	StatusInfo  *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData  customDataJSON      `json:"customData,omitempty"`
}

// decodeGet15118EVCertificate decodes Get15118EVCertificateRequest and
// Get15118EVCertificateResponse.
func decodeGet15118EVCertificate(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *get15118evcertificate.Request:
		return true, decodeInto(
			target,
			payload,
			sectionGet15118EVCertificateRequest,
			readGet15118EVCertificateRequest,
			get15118evcertificate.NewRequest,
		)
	case *get15118evcertificate.Response:
		return true, decodeInto(
			target,
			payload,
			sectionGet15118EVCertificateResponse,
			readGet15118EVCertificateResponse,
			get15118evcertificate.NewResponse,
		)
	default:
		return false, nil
	}
}

// readGet15118EVCertificateRequest reads the fields of
// Get15118EVCertificateRequest.
func readGet15118EVCertificateRequest(
	obj *object,
) get15118evcertificate.RequestFields {
	return get15118evcertificate.RequestFields{
		Iso15118SchemaVersion: required(
			obj,
			"iso15118SchemaVersion",
			string50(),
		),
		Action: required(
			obj,
			"action",
			fromText(
				"CertificateActionEnumType",
				types.ParseCertificateActionEnumType,
			),
		),
		ExiRequest: required(obj, "exiRequest", string5600()),
		CustomData: optional(obj, "customData", customData),
	}
}

// readGet15118EVCertificateResponse reads the fields of
// Get15118EVCertificateResponse.
func readGet15118EVCertificateResponse(
	obj *object,
) get15118evcertificate.ResponseFields {
	return get15118evcertificate.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"Iso15118EVCertificateStatusEnumType",
				types.ParseIso15118EVCertificateStatusEnumType,
			),
		),
		ExiResponse: required(obj, "exiResponse", string5600()),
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

// encodeGet15118EVCertificate encodes Get15118EVCertificateRequest and
// Get15118EVCertificateResponse.
func encodeGet15118EVCertificate(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case get15118evcertificate.Request:
		return encodeMessage(
			sectionGet15118EVCertificateRequest,
			fieldsGet15118EVCertificateRequest(value),
			get15118evcertificate.NewRequest,
			formGet15118EVCertificateRequest,
		)
	case get15118evcertificate.Response:
		return encodeMessage(
			sectionGet15118EVCertificateResponse,
			fieldsGet15118EVCertificateResponse(value),
			get15118evcertificate.NewResponse,
			formGet15118EVCertificateResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsGet15118EVCertificateRequest returns the fields of value.
func fieldsGet15118EVCertificateRequest(
	value get15118evcertificate.Request,
) get15118evcertificate.RequestFields {
	return get15118evcertificate.RequestFields{
		Iso15118SchemaVersion: value.Iso15118SchemaVersion(),
		Action:                value.Action(),
		ExiRequest:            value.ExiRequest(),
		CustomData:            value.CustomData(),
	}
}

// fieldsGet15118EVCertificateResponse returns the fields of value.
func fieldsGet15118EVCertificateResponse(
	value get15118evcertificate.Response,
) get15118evcertificate.ResponseFields {
	return get15118evcertificate.ResponseFields{
		Status:      value.Status(),
		ExiResponse: value.ExiResponse(),
		StatusInfo:  value.StatusInfo(),
		CustomData:  value.CustomData(),
	}
}

// formGet15118EVCertificateRequest returns the JSON form of the fields of
// Get15118EVCertificateRequest.
func formGet15118EVCertificateRequest(
	fields get15118evcertificate.RequestFields,
) get15118EVCertificateRequestJSON {
	return get15118EVCertificateRequestJSON{
		Iso15118SchemaVersion: text(fields.Iso15118SchemaVersion),
		Action:                enum(fields.Action),
		ExiRequest:            text(fields.ExiRequest),
		CustomData:            optionalCustomData(fields.CustomData),
	}
}

// formGet15118EVCertificateResponse returns the JSON form of the fields of
// Get15118EVCertificateResponse.
func formGet15118EVCertificateResponse(
	fields get15118evcertificate.ResponseFields,
) get15118EVCertificateResponseJSON {
	return get15118EVCertificateResponseJSON{
		Status:      enum(fields.Status),
		ExiResponse: text(fields.ExiResponse),
		StatusInfo:  optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData:  optionalCustomData(fields.CustomData),
	}
}
