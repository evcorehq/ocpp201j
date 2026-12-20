package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/sendlocallist"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of SendLocalListRequest and SendLocalListResponse in OCPP 2.0.1 Part
// 2.
const (
	sectionSendLocalListRequest  = "Messages 1.50.1"
	sectionSendLocalListResponse = "Messages 1.50.2"
)

// sendLocalListRequestJSON is the JSON form of SendLocalListRequest (Messages
// 1.50.1).
type sendLocalListRequestJSON struct {
	VersionNumber          int32                   `json:"versionNumber"`
	UpdateType             string                  `json:"updateType"`
	LocalAuthorizationList []authorizationDataJSON `json:"localAuthorizationList,omitempty"`
	CustomData             customDataJSON          `json:"customData,omitempty"`
}

// sendLocalListResponseJSON is the JSON form of SendLocalListResponse (Messages
// 1.50.2).
type sendLocalListResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeSendLocalList decodes SendLocalListRequest and SendLocalListResponse.
func decodeSendLocalList(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *sendlocallist.Request:
		return true, decodeInto(
			target,
			payload,
			sectionSendLocalListRequest,
			readSendLocalListRequest,
			sendlocallist.NewRequest,
		)
	case *sendlocallist.Response:
		return true, decodeInto(
			target,
			payload,
			sectionSendLocalListResponse,
			readSendLocalListResponse,
			sendlocallist.NewResponse,
		)
	default:
		return false, nil
	}
}

// readSendLocalListRequest reads the fields of SendLocalListRequest.
func readSendLocalListRequest(obj *object) sendlocallist.RequestFields {
	return sendlocallist.RequestFields{
		VersionNumber: required(obj, "versionNumber", integer),
		UpdateType: required(
			obj,
			"updateType",
			fromText("UpdateEnumType", types.ParseUpdateEnumType),
		),
		LocalAuthorizationList: optionalList(
			obj,
			"localAuthorizationList",
			list(
				"AuthorizationData",
				"0..*",
				class(
					"AuthorizationData",
					"Datatypes 2.4",
					readAuthorizationData,
					types.NewAuthorizationData,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readSendLocalListResponse reads the fields of SendLocalListResponse.
func readSendLocalListResponse(obj *object) sendlocallist.ResponseFields {
	return sendlocallist.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"SendLocalListStatusEnumType",
				types.ParseSendLocalListStatusEnumType,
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

// encodeSendLocalList encodes SendLocalListRequest and SendLocalListResponse.
func encodeSendLocalList(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case sendlocallist.Request:
		return encodeMessage(
			sectionSendLocalListRequest,
			fieldsSendLocalListRequest(value),
			sendlocallist.NewRequest,
			formSendLocalListRequest,
		)
	case sendlocallist.Response:
		return encodeMessage(
			sectionSendLocalListResponse,
			fieldsSendLocalListResponse(value),
			sendlocallist.NewResponse,
			formSendLocalListResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsSendLocalListRequest returns the fields of value.
func fieldsSendLocalListRequest(
	value sendlocallist.Request,
) sendlocallist.RequestFields {
	return sendlocallist.RequestFields{
		VersionNumber:          value.VersionNumber(),
		UpdateType:             value.UpdateType(),
		LocalAuthorizationList: value.LocalAuthorizationList(),
		CustomData:             value.CustomData(),
	}
}

// fieldsSendLocalListResponse returns the fields of value.
func fieldsSendLocalListResponse(
	value sendlocallist.Response,
) sendlocallist.ResponseFields {
	return sendlocallist.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formSendLocalListRequest returns the JSON form of the fields of
// SendLocalListRequest.
func formSendLocalListRequest(
	fields sendlocallist.RequestFields,
) sendLocalListRequestJSON {
	return sendLocalListRequestJSON{
		VersionNumber: integerNumber(fields.VersionNumber),
		UpdateType:    enum(fields.UpdateType),
		LocalAuthorizationList: listOf(
			fields.LocalAuthorizationList,
			encodeAuthorizationData,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formSendLocalListResponse returns the JSON form of the fields of
// SendLocalListResponse.
func formSendLocalListResponse(
	fields sendlocallist.ResponseFields,
) sendLocalListResponseJSON {
	return sendLocalListResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
