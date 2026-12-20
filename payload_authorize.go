package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/authorize"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of AuthorizeRequest and AuthorizeResponse in OCPP 2.0.1 Part 2.
const (
	sectionAuthorizeRequest  = "Messages 1.1.1"
	sectionAuthorizeResponse = "Messages 1.1.2"
)

// authorizeRequestJSON is the JSON form of AuthorizeRequest (Messages 1.1.1).
type authorizeRequestJSON struct {
	Certificate                 *string                   `json:"certificate,omitempty"`
	IdToken                     idTokenTypeJSON           `json:"idToken"`
	Iso15118CertificateHashData []ocspRequestDataTypeJSON `json:"iso15118CertificateHashData,omitempty"`
	CustomData                  customDataJSON            `json:"customData,omitempty"`
}

// authorizeResponseJSON is the JSON form of AuthorizeResponse (Messages 1.1.2).
type authorizeResponseJSON struct {
	CertificateStatus *string             `json:"certificateStatus,omitempty"`
	IdTokenInfo       idTokenInfoTypeJSON `json:"idTokenInfo"`
	CustomData        customDataJSON      `json:"customData,omitempty"`
}

// decodeAuthorize decodes AuthorizeRequest and AuthorizeResponse.
func decodeAuthorize(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *authorize.Request:
		return true, decodeInto(
			target,
			payload,
			sectionAuthorizeRequest,
			readAuthorizeRequest,
			authorize.NewRequest,
		)
	case *authorize.Response:
		return true, decodeInto(
			target,
			payload,
			sectionAuthorizeResponse,
			readAuthorizeResponse,
			authorize.NewResponse,
		)
	default:
		return false, nil
	}
}

// readAuthorizeRequest reads the fields of AuthorizeRequest.
func readAuthorizeRequest(obj *object) authorize.RequestFields {
	return authorize.RequestFields{
		Certificate: optional(obj, "certificate", string5500()),
		IdToken: required(
			obj,
			"idToken",
			class(
				"IdTokenType",
				"Datatypes 2.28",
				readIdTokenType,
				types.NewIdTokenType,
			),
		),
		Iso15118CertificateHashData: optionalList(
			obj,
			"iso15118CertificateHashData",
			list(
				"OCSPRequestDataType",
				"0..4",
				class(
					"OCSPRequestDataType",
					"Datatypes 2.36",
					readOCSPRequestDataType,
					types.NewOCSPRequestDataType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readAuthorizeResponse reads the fields of AuthorizeResponse.
func readAuthorizeResponse(obj *object) authorize.ResponseFields {
	return authorize.ResponseFields{
		CertificateStatus: optional(
			obj,
			"certificateStatus",
			fromText(
				"AuthorizeCertificateStatusEnumType",
				types.ParseAuthorizeCertificateStatusEnumType,
			),
		),
		IdTokenInfo: required(
			obj,
			"idTokenInfo",
			class(
				"IdTokenInfoType",
				"Datatypes 2.27",
				readIdTokenInfoType,
				types.NewIdTokenInfoType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeAuthorize encodes AuthorizeRequest and AuthorizeResponse.
func encodeAuthorize(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case authorize.Request:
		return encodeMessage(
			sectionAuthorizeRequest,
			fieldsAuthorizeRequest(value),
			authorize.NewRequest,
			formAuthorizeRequest,
		)
	case authorize.Response:
		return encodeMessage(
			sectionAuthorizeResponse,
			fieldsAuthorizeResponse(value),
			authorize.NewResponse,
			formAuthorizeResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsAuthorizeRequest returns the fields of value.
func fieldsAuthorizeRequest(value authorize.Request) authorize.RequestFields {
	return authorize.RequestFields{
		Certificate:                 value.Certificate(),
		IdToken:                     value.IdToken(),
		Iso15118CertificateHashData: value.Iso15118CertificateHashData(),
		CustomData:                  value.CustomData(),
	}
}

// fieldsAuthorizeResponse returns the fields of value.
func fieldsAuthorizeResponse(
	value authorize.Response,
) authorize.ResponseFields {
	return authorize.ResponseFields{
		CertificateStatus: value.CertificateStatus(),
		IdTokenInfo:       value.IdTokenInfo(),
		CustomData:        value.CustomData(),
	}
}

// formAuthorizeRequest returns the JSON form of the fields of AuthorizeRequest.
func formAuthorizeRequest(fields authorize.RequestFields) authorizeRequestJSON {
	return authorizeRequestJSON{
		Certificate: optionalText(fields.Certificate),
		IdToken:     encodeIdTokenType(fields.IdToken),
		Iso15118CertificateHashData: listOf(
			fields.Iso15118CertificateHashData,
			encodeOCSPRequestDataType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formAuthorizeResponse returns the JSON form of the fields of
// AuthorizeResponse.
func formAuthorizeResponse(
	fields authorize.ResponseFields,
) authorizeResponseJSON {
	return authorizeResponseJSON{
		CertificateStatus: optionalEnum(fields.CertificateStatus),
		IdTokenInfo:       encodeIdTokenInfoType(fields.IdTokenInfo),
		CustomData:        optionalCustomData(fields.CustomData),
	}
}
