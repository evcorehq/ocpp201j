package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/getchargingprofiles"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of GetChargingProfilesRequest and GetChargingProfilesResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionGetChargingProfilesRequest  = "Messages 1.19.1"
	sectionGetChargingProfilesResponse = "Messages 1.19.2"
)

// getChargingProfilesRequestJSON is the JSON form of GetChargingProfilesRequest
// (Messages 1.19.1).
type getChargingProfilesRequestJSON struct {
	RequestId       int32                            `json:"requestId"`
	EvseId          *int32                           `json:"evseId,omitempty"`
	ChargingProfile chargingProfileCriterionTypeJSON `json:"chargingProfile"`
	CustomData      customDataJSON                   `json:"customData,omitempty"`
}

// getChargingProfilesResponseJSON is the JSON form of
// GetChargingProfilesResponse (Messages 1.19.2).
type getChargingProfilesResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeGetChargingProfiles decodes GetChargingProfilesRequest and
// GetChargingProfilesResponse.
func decodeGetChargingProfiles(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *getchargingprofiles.Request:
		return true, decodeInto(
			target,
			payload,
			sectionGetChargingProfilesRequest,
			readGetChargingProfilesRequest,
			alwaysValid(getchargingprofiles.NewRequest),
		)
	case *getchargingprofiles.Response:
		return true, decodeInto(
			target,
			payload,
			sectionGetChargingProfilesResponse,
			readGetChargingProfilesResponse,
			getchargingprofiles.NewResponse,
		)
	default:
		return false, nil
	}
}

// readGetChargingProfilesRequest reads the fields of
// GetChargingProfilesRequest.
func readGetChargingProfilesRequest(
	obj *object,
) getchargingprofiles.RequestFields {
	return getchargingprofiles.RequestFields{
		RequestId: required(obj, "requestId", integer),
		EvseId:    optional(obj, "evseId", integer),
		ChargingProfile: required(
			obj,
			"chargingProfile",
			class(
				"ChargingProfileCriterionType",
				"Datatypes 2.9",
				readChargingProfileCriterionType,
				types.NewChargingProfileCriterionType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readGetChargingProfilesResponse reads the fields of
// GetChargingProfilesResponse.
func readGetChargingProfilesResponse(
	obj *object,
) getchargingprofiles.ResponseFields {
	return getchargingprofiles.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"GetChargingProfileStatusEnumType",
				types.ParseGetChargingProfileStatusEnumType,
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

// encodeGetChargingProfiles encodes GetChargingProfilesRequest and
// GetChargingProfilesResponse.
func encodeGetChargingProfiles(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getchargingprofiles.Request:
		return encodeMessage(
			sectionGetChargingProfilesRequest,
			fieldsGetChargingProfilesRequest(value),
			alwaysValid(getchargingprofiles.NewRequest),
			formGetChargingProfilesRequest,
		)
	case getchargingprofiles.Response:
		return encodeMessage(
			sectionGetChargingProfilesResponse,
			fieldsGetChargingProfilesResponse(value),
			getchargingprofiles.NewResponse,
			formGetChargingProfilesResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsGetChargingProfilesRequest returns the fields of value.
func fieldsGetChargingProfilesRequest(
	value getchargingprofiles.Request,
) getchargingprofiles.RequestFields {
	return getchargingprofiles.RequestFields{
		RequestId:       value.RequestId(),
		EvseId:          value.EvseId(),
		ChargingProfile: value.ChargingProfile(),
		CustomData:      value.CustomData(),
	}
}

// fieldsGetChargingProfilesResponse returns the fields of value.
func fieldsGetChargingProfilesResponse(
	value getchargingprofiles.Response,
) getchargingprofiles.ResponseFields {
	return getchargingprofiles.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formGetChargingProfilesRequest returns the JSON form of the fields of
// GetChargingProfilesRequest.
func formGetChargingProfilesRequest(
	fields getchargingprofiles.RequestFields,
) getChargingProfilesRequestJSON {
	return getChargingProfilesRequestJSON{
		RequestId: integerNumber(fields.RequestId),
		EvseId:    optionalInteger(fields.EvseId),
		ChargingProfile: encodeChargingProfileCriterionType(
			fields.ChargingProfile,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formGetChargingProfilesResponse returns the JSON form of the fields of
// GetChargingProfilesResponse.
func formGetChargingProfilesResponse(
	fields getchargingprofiles.ResponseFields,
) getChargingProfilesResponseJSON {
	return getChargingProfilesResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
