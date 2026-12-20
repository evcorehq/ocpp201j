package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/getinstalledcertificateids"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of GetInstalledCertificateIdsRequest and
// GetInstalledCertificateIdsResponse in OCPP 2.0.1 Part 2.
const (
	sectionGetInstalledCertificateIdsRequest  = "Messages 1.22.1"
	sectionGetInstalledCertificateIdsResponse = "Messages 1.22.2"
)

// getInstalledCertificateIdsRequestJSON is the JSON form of
// GetInstalledCertificateIdsRequest (Messages 1.22.1).
type getInstalledCertificateIdsRequestJSON struct {
	CertificateType []string       `json:"certificateType,omitempty"`
	CustomData      customDataJSON `json:"customData,omitempty"`
}

// getInstalledCertificateIdsResponseJSON is the JSON form of
// GetInstalledCertificateIdsResponse (Messages 1.22.2).
type getInstalledCertificateIdsResponseJSON struct {
	Status                   string                             `json:"status"`
	CertificateHashDataChain []certificateHashDataChainTypeJSON `json:"certificateHashDataChain,omitempty"`
	StatusInfo               *statusInfoTypeJSON                `json:"statusInfo,omitempty"`
	CustomData               customDataJSON                     `json:"customData,omitempty"`
}

// decodeGetInstalledCertificateIds decodes GetInstalledCertificateIdsRequest
// and GetInstalledCertificateIdsResponse.
func decodeGetInstalledCertificateIds(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *getinstalledcertificateids.Request:
		return true, decodeInto(
			target,
			payload,
			sectionGetInstalledCertificateIdsRequest,
			readGetInstalledCertificateIdsRequest,
			getinstalledcertificateids.NewRequest,
		)
	case *getinstalledcertificateids.Response:
		return true, decodeInto(
			target,
			payload,
			sectionGetInstalledCertificateIdsResponse,
			readGetInstalledCertificateIdsResponse,
			getinstalledcertificateids.NewResponse,
		)
	default:
		return false, nil
	}
}

// readGetInstalledCertificateIdsRequest reads the fields of
// GetInstalledCertificateIdsRequest.
func readGetInstalledCertificateIdsRequest(
	obj *object,
) getinstalledcertificateids.RequestFields {
	return getinstalledcertificateids.RequestFields{
		CertificateType: optionalList(
			obj,
			"certificateType",
			list(
				"GetCertificateIdUseEnumType",
				"0..*",
				fromText(
					"GetCertificateIdUseEnumType",
					types.ParseGetCertificateIdUseEnumType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readGetInstalledCertificateIdsResponse reads the fields of
// GetInstalledCertificateIdsResponse.
func readGetInstalledCertificateIdsResponse(
	obj *object,
) getinstalledcertificateids.ResponseFields {
	return getinstalledcertificateids.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"GetInstalledCertificateStatusEnumType",
				types.ParseGetInstalledCertificateStatusEnumType,
			),
		),
		CertificateHashDataChain: optionalList(
			obj,
			"certificateHashDataChain",
			list(
				"CertificateHashDataChainType",
				"0..*",
				class(
					"CertificateHashDataChainType",
					"Datatypes 2.5",
					readCertificateHashDataChainType,
					types.NewCertificateHashDataChainType,
				),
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

// encodeGetInstalledCertificateIds encodes GetInstalledCertificateIdsRequest
// and GetInstalledCertificateIdsResponse.
func encodeGetInstalledCertificateIds(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getinstalledcertificateids.Request:
		return encodeMessage(
			sectionGetInstalledCertificateIdsRequest,
			fieldsGetInstalledCertificateIdsRequest(value),
			getinstalledcertificateids.NewRequest,
			formGetInstalledCertificateIdsRequest,
		)
	case getinstalledcertificateids.Response:
		return encodeMessage(
			sectionGetInstalledCertificateIdsResponse,
			fieldsGetInstalledCertificateIdsResponse(value),
			getinstalledcertificateids.NewResponse,
			formGetInstalledCertificateIdsResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsGetInstalledCertificateIdsRequest returns the fields of value.
func fieldsGetInstalledCertificateIdsRequest(
	value getinstalledcertificateids.Request,
) getinstalledcertificateids.RequestFields {
	return getinstalledcertificateids.RequestFields{
		CertificateType: value.CertificateType(),
		CustomData:      value.CustomData(),
	}
}

// fieldsGetInstalledCertificateIdsResponse returns the fields of value.
func fieldsGetInstalledCertificateIdsResponse(
	value getinstalledcertificateids.Response,
) getinstalledcertificateids.ResponseFields {
	return getinstalledcertificateids.ResponseFields{
		Status:                   value.Status(),
		CertificateHashDataChain: value.CertificateHashDataChain(),
		StatusInfo:               value.StatusInfo(),
		CustomData:               value.CustomData(),
	}
}

// formGetInstalledCertificateIdsRequest returns the JSON form of the fields of
// GetInstalledCertificateIdsRequest.
func formGetInstalledCertificateIdsRequest(
	fields getinstalledcertificateids.RequestFields,
) getInstalledCertificateIdsRequestJSON {
	return getInstalledCertificateIdsRequestJSON{
		CertificateType: listOf(
			fields.CertificateType,
			enum[types.GetCertificateIdUseEnumType],
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formGetInstalledCertificateIdsResponse returns the JSON form of the fields of
// GetInstalledCertificateIdsResponse.
func formGetInstalledCertificateIdsResponse(
	fields getinstalledcertificateids.ResponseFields,
) getInstalledCertificateIdsResponseJSON {
	return getInstalledCertificateIdsResponseJSON{
		Status: enum(fields.Status),
		CertificateHashDataChain: listOf(
			fields.CertificateHashDataChain,
			encodeCertificateHashDataChainType,
		),
		StatusInfo: optionalClass(
			fields.StatusInfo,
			encodeStatusInfoType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
