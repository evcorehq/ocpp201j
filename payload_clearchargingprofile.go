package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/clearchargingprofile"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of ClearChargingProfileRequest and ClearChargingProfileResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionClearChargingProfileRequest  = "Messages 1.7.1"
	sectionClearChargingProfileResponse = "Messages 1.7.2"
)

// clearChargingProfileRequestJSON is the JSON form of
// ClearChargingProfileRequest (Messages 1.7.1).
type clearChargingProfileRequestJSON struct {
	ChargingProfileId       *int32                        `json:"chargingProfileId,omitempty"`
	ChargingProfileCriteria *clearChargingProfileTypeJSON `json:"chargingProfileCriteria,omitempty"`
	CustomData              customDataJSON                `json:"customData,omitempty"`
}

// clearChargingProfileResponseJSON is the JSON form of
// ClearChargingProfileResponse (Messages 1.7.2).
type clearChargingProfileResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeClearChargingProfile decodes ClearChargingProfileRequest and
// ClearChargingProfileResponse.
func decodeClearChargingProfile(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *clearchargingprofile.Request:
		return true, decodeInto(
			target,
			payload,
			sectionClearChargingProfileRequest,
			readClearChargingProfileRequest,
			alwaysValid(clearchargingprofile.NewRequest),
		)
	case *clearchargingprofile.Response:
		return true, decodeInto(
			target,
			payload,
			sectionClearChargingProfileResponse,
			readClearChargingProfileResponse,
			clearchargingprofile.NewResponse,
		)
	default:
		return false, nil
	}
}

// readClearChargingProfileRequest reads the fields of
// ClearChargingProfileRequest.
func readClearChargingProfileRequest(
	obj *object,
) clearchargingprofile.RequestFields {
	return clearchargingprofile.RequestFields{
		ChargingProfileId: optional(obj, "chargingProfileId", integer),
		ChargingProfileCriteria: optional(
			obj,
			"chargingProfileCriteria",
			class(
				"ClearChargingProfileType",
				"Datatypes 2.14",
				readClearChargingProfileType,
				types.NewClearChargingProfileType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readClearChargingProfileResponse reads the fields of
// ClearChargingProfileResponse.
func readClearChargingProfileResponse(
	obj *object,
) clearchargingprofile.ResponseFields {
	return clearchargingprofile.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"ClearChargingProfileStatusEnumType",
				types.ParseClearChargingProfileStatusEnumType,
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

// encodeClearChargingProfile encodes ClearChargingProfileRequest and
// ClearChargingProfileResponse.
func encodeClearChargingProfile(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case clearchargingprofile.Request:
		return encodeMessage(
			sectionClearChargingProfileRequest,
			fieldsClearChargingProfileRequest(value),
			alwaysValid(clearchargingprofile.NewRequest),
			formClearChargingProfileRequest,
		)
	case clearchargingprofile.Response:
		return encodeMessage(
			sectionClearChargingProfileResponse,
			fieldsClearChargingProfileResponse(value),
			clearchargingprofile.NewResponse,
			formClearChargingProfileResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsClearChargingProfileRequest returns the fields of value.
func fieldsClearChargingProfileRequest(
	value clearchargingprofile.Request,
) clearchargingprofile.RequestFields {
	return clearchargingprofile.RequestFields{
		ChargingProfileId:       value.ChargingProfileId(),
		ChargingProfileCriteria: value.ChargingProfileCriteria(),
		CustomData:              value.CustomData(),
	}
}

// fieldsClearChargingProfileResponse returns the fields of value.
func fieldsClearChargingProfileResponse(
	value clearchargingprofile.Response,
) clearchargingprofile.ResponseFields {
	return clearchargingprofile.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formClearChargingProfileRequest returns the JSON form of the fields of
// ClearChargingProfileRequest.
func formClearChargingProfileRequest(
	fields clearchargingprofile.RequestFields,
) clearChargingProfileRequestJSON {
	return clearChargingProfileRequestJSON{
		ChargingProfileId: optionalInteger(fields.ChargingProfileId),
		ChargingProfileCriteria: optionalClass(
			fields.ChargingProfileCriteria,
			encodeClearChargingProfileType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formClearChargingProfileResponse returns the JSON form of the fields of
// ClearChargingProfileResponse.
func formClearChargingProfileResponse(
	fields clearchargingprofile.ResponseFields,
) clearChargingProfileResponseJSON {
	return clearChargingProfileResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
