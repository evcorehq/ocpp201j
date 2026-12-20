package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/customerinformation"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of CustomerInformationRequest and CustomerInformationResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionCustomerInformationRequest  = "Messages 1.12.1"
	sectionCustomerInformationResponse = "Messages 1.12.2"
)

// customerInformationRequestJSON is the JSON form of CustomerInformationRequest
// (Messages 1.12.1).
type customerInformationRequestJSON struct {
	RequestId           int32                        `json:"requestId"`
	Report              bool                         `json:"report"`
	Clear               bool                         `json:"clear"`
	CustomerIdentifier  *string                      `json:"customerIdentifier,omitempty"`
	IdToken             *idTokenTypeJSON             `json:"idToken,omitempty"`
	CustomerCertificate *certificateHashDataTypeJSON `json:"customerCertificate,omitempty"`
	CustomData          customDataJSON               `json:"customData,omitempty"`
}

// customerInformationResponseJSON is the JSON form of
// CustomerInformationResponse (Messages 1.12.2).
type customerInformationResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeCustomerInformation decodes CustomerInformationRequest and
// CustomerInformationResponse.
func decodeCustomerInformation(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *customerinformation.Request:
		return true, decodeInto(
			target,
			payload,
			sectionCustomerInformationRequest,
			readCustomerInformationRequest,
			customerinformation.NewRequest,
		)
	case *customerinformation.Response:
		return true, decodeInto(
			target,
			payload,
			sectionCustomerInformationResponse,
			readCustomerInformationResponse,
			customerinformation.NewResponse,
		)
	default:
		return false, nil
	}
}

// readCustomerInformationRequest reads the fields of
// CustomerInformationRequest.
func readCustomerInformationRequest(
	obj *object,
) customerinformation.RequestFields {
	return customerinformation.RequestFields{
		RequestId:          required(obj, "requestId", integer),
		Report:             required(obj, "report", boolean),
		Clear:              required(obj, "clear", boolean),
		CustomerIdentifier: optional(obj, "customerIdentifier", string64()),
		IdToken: optional(
			obj,
			"idToken",
			class(
				"IdTokenType",
				"Datatypes 2.28",
				readIdTokenType,
				types.NewIdTokenType,
			),
		),
		CustomerCertificate: optional(
			obj,
			"customerCertificate",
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

// readCustomerInformationResponse reads the fields of
// CustomerInformationResponse.
func readCustomerInformationResponse(
	obj *object,
) customerinformation.ResponseFields {
	return customerinformation.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"CustomerInformationStatusEnumType",
				types.ParseCustomerInformationStatusEnumType,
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

// encodeCustomerInformation encodes CustomerInformationRequest and
// CustomerInformationResponse.
func encodeCustomerInformation(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case customerinformation.Request:
		return encodeMessage(
			sectionCustomerInformationRequest,
			fieldsCustomerInformationRequest(value),
			customerinformation.NewRequest,
			formCustomerInformationRequest,
		)
	case customerinformation.Response:
		return encodeMessage(
			sectionCustomerInformationResponse,
			fieldsCustomerInformationResponse(value),
			customerinformation.NewResponse,
			formCustomerInformationResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsCustomerInformationRequest returns the fields of value.
func fieldsCustomerInformationRequest(
	value customerinformation.Request,
) customerinformation.RequestFields {
	return customerinformation.RequestFields{
		RequestId:           value.RequestId(),
		Report:              value.Report(),
		Clear:               value.Clear(),
		CustomerIdentifier:  value.CustomerIdentifier(),
		IdToken:             value.IdToken(),
		CustomerCertificate: value.CustomerCertificate(),
		CustomData:          value.CustomData(),
	}
}

// fieldsCustomerInformationResponse returns the fields of value.
func fieldsCustomerInformationResponse(
	value customerinformation.Response,
) customerinformation.ResponseFields {
	return customerinformation.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formCustomerInformationRequest returns the JSON form of the fields of
// CustomerInformationRequest.
func formCustomerInformationRequest(
	fields customerinformation.RequestFields,
) customerInformationRequestJSON {
	return customerInformationRequestJSON{
		RequestId:          integerNumber(fields.RequestId),
		Report:             fields.Report,
		Clear:              fields.Clear,
		CustomerIdentifier: optionalText(fields.CustomerIdentifier),
		IdToken:            optionalClass(fields.IdToken, encodeIdTokenType),
		CustomerCertificate: optionalClass(
			fields.CustomerCertificate,
			encodeCertificateHashDataType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formCustomerInformationResponse returns the JSON form of the fields of
// CustomerInformationResponse.
func formCustomerInformationResponse(
	fields customerinformation.ResponseFields,
) customerInformationResponseJSON {
	return customerInformationResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
