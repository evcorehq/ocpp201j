package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/setchargingprofile"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of SetChargingProfileRequest and SetChargingProfileResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionSetChargingProfileRequest  = "Messages 1.51.1"
	sectionSetChargingProfileResponse = "Messages 1.51.2"
)

// setChargingProfileRequestJSON is the JSON form of SetChargingProfileRequest
// (Messages 1.51.1).
type setChargingProfileRequestJSON struct {
	EvseId          int32                   `json:"evseId"`
	ChargingProfile chargingProfileTypeJSON `json:"chargingProfile"`
	CustomData      customDataJSON          `json:"customData,omitempty"`
}

// setChargingProfileResponseJSON is the JSON form of SetChargingProfileResponse
// (Messages 1.51.2).
type setChargingProfileResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeSetChargingProfile decodes SetChargingProfileRequest and
// SetChargingProfileResponse.
func decodeSetChargingProfile(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *setchargingprofile.Request:
		return true, decodeInto(
			target,
			payload,
			sectionSetChargingProfileRequest,
			readSetChargingProfileRequest,
			setchargingprofile.NewRequest,
		)
	case *setchargingprofile.Response:
		return true, decodeInto(
			target,
			payload,
			sectionSetChargingProfileResponse,
			readSetChargingProfileResponse,
			setchargingprofile.NewResponse,
		)
	default:
		return false, nil
	}
}

// readSetChargingProfileRequest reads the fields of SetChargingProfileRequest.
func readSetChargingProfileRequest(
	obj *object,
) setchargingprofile.RequestFields {
	return setchargingprofile.RequestFields{
		EvseId: required(obj, "evseId", integer),
		ChargingProfile: required(
			obj,
			"chargingProfile",
			class(
				"ChargingProfileType",
				"Datatypes 2.10",
				readChargingProfileType,
				types.NewChargingProfileType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readSetChargingProfileResponse reads the fields of
// SetChargingProfileResponse.
func readSetChargingProfileResponse(
	obj *object,
) setchargingprofile.ResponseFields {
	return setchargingprofile.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"ChargingProfileStatusEnumType",
				types.ParseChargingProfileStatusEnumType,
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

// encodeSetChargingProfile encodes SetChargingProfileRequest and
// SetChargingProfileResponse.
func encodeSetChargingProfile(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case setchargingprofile.Request:
		return encodeMessage(
			sectionSetChargingProfileRequest,
			fieldsSetChargingProfileRequest(value),
			setchargingprofile.NewRequest,
			formSetChargingProfileRequest,
		)
	case setchargingprofile.Response:
		return encodeMessage(
			sectionSetChargingProfileResponse,
			fieldsSetChargingProfileResponse(value),
			setchargingprofile.NewResponse,
			formSetChargingProfileResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsSetChargingProfileRequest returns the fields of value.
func fieldsSetChargingProfileRequest(
	value setchargingprofile.Request,
) setchargingprofile.RequestFields {
	return setchargingprofile.RequestFields{
		EvseId:          value.EvseId(),
		ChargingProfile: value.ChargingProfile(),
		CustomData:      value.CustomData(),
	}
}

// fieldsSetChargingProfileResponse returns the fields of value.
func fieldsSetChargingProfileResponse(
	value setchargingprofile.Response,
) setchargingprofile.ResponseFields {
	return setchargingprofile.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formSetChargingProfileRequest returns the JSON form of the fields of
// SetChargingProfileRequest.
func formSetChargingProfileRequest(
	fields setchargingprofile.RequestFields,
) setChargingProfileRequestJSON {
	return setChargingProfileRequestJSON{
		EvseId:          integerNumber(fields.EvseId),
		ChargingProfile: encodeChargingProfileType(fields.ChargingProfile),
		CustomData:      optionalCustomData(fields.CustomData),
	}
}

// formSetChargingProfileResponse returns the JSON form of the fields of
// SetChargingProfileResponse.
func formSetChargingProfileResponse(
	fields setchargingprofile.ResponseFields,
) setChargingProfileResponseJSON {
	return setChargingProfileResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
