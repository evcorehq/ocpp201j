package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/setnetworkprofile"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of SetNetworkProfileRequest and SetNetworkProfileResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionSetNetworkProfileRequest  = "Messages 1.55.1"
	sectionSetNetworkProfileResponse = "Messages 1.55.2"
)

// setNetworkProfileRequestJSON is the JSON form of SetNetworkProfileRequest
// (Messages 1.55.1).
type setNetworkProfileRequestJSON struct {
	ConfigurationSlot int32                            `json:"configurationSlot"`
	ConnectionData    networkConnectionProfileTypeJSON `json:"connectionData"`
	CustomData        customDataJSON                   `json:"customData,omitempty"`
}

// setNetworkProfileResponseJSON is the JSON form of SetNetworkProfileResponse
// (Messages 1.55.2).
type setNetworkProfileResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeSetNetworkProfile decodes SetNetworkProfileRequest and
// SetNetworkProfileResponse.
func decodeSetNetworkProfile(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *setnetworkprofile.Request:
		return true, decodeInto(
			target,
			payload,
			sectionSetNetworkProfileRequest,
			readSetNetworkProfileRequest,
			setnetworkprofile.NewRequest,
		)
	case *setnetworkprofile.Response:
		return true, decodeInto(
			target,
			payload,
			sectionSetNetworkProfileResponse,
			readSetNetworkProfileResponse,
			setnetworkprofile.NewResponse,
		)
	default:
		return false, nil
	}
}

// readSetNetworkProfileRequest reads the fields of SetNetworkProfileRequest.
func readSetNetworkProfileRequest(obj *object) setnetworkprofile.RequestFields {
	return setnetworkprofile.RequestFields{
		ConfigurationSlot: required(obj, "configurationSlot", integer),
		ConnectionData: required(
			obj,
			"connectionData",
			class(
				"NetworkConnectionProfileType",
				"Datatypes 2.35",
				readNetworkConnectionProfileType,
				types.NewNetworkConnectionProfileType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readSetNetworkProfileResponse reads the fields of SetNetworkProfileResponse.
func readSetNetworkProfileResponse(
	obj *object,
) setnetworkprofile.ResponseFields {
	return setnetworkprofile.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"SetNetworkProfileStatusEnumType",
				types.ParseSetNetworkProfileStatusEnumType,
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

// encodeSetNetworkProfile encodes SetNetworkProfileRequest and
// SetNetworkProfileResponse.
func encodeSetNetworkProfile(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case setnetworkprofile.Request:
		return encodeMessage(
			sectionSetNetworkProfileRequest,
			fieldsSetNetworkProfileRequest(value),
			setnetworkprofile.NewRequest,
			formSetNetworkProfileRequest,
		)
	case setnetworkprofile.Response:
		return encodeMessage(
			sectionSetNetworkProfileResponse,
			fieldsSetNetworkProfileResponse(value),
			setnetworkprofile.NewResponse,
			formSetNetworkProfileResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsSetNetworkProfileRequest returns the fields of value.
func fieldsSetNetworkProfileRequest(
	value setnetworkprofile.Request,
) setnetworkprofile.RequestFields {
	return setnetworkprofile.RequestFields{
		ConfigurationSlot: value.ConfigurationSlot(),
		ConnectionData:    value.ConnectionData(),
		CustomData:        value.CustomData(),
	}
}

// fieldsSetNetworkProfileResponse returns the fields of value.
func fieldsSetNetworkProfileResponse(
	value setnetworkprofile.Response,
) setnetworkprofile.ResponseFields {
	return setnetworkprofile.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formSetNetworkProfileRequest returns the JSON form of the fields of
// SetNetworkProfileRequest.
func formSetNetworkProfileRequest(
	fields setnetworkprofile.RequestFields,
) setNetworkProfileRequestJSON {
	return setNetworkProfileRequestJSON{
		ConfigurationSlot: integerNumber(fields.ConfigurationSlot),
		ConnectionData: encodeNetworkConnectionProfileType(
			fields.ConnectionData,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formSetNetworkProfileResponse returns the JSON form of the fields of
// SetNetworkProfileResponse.
func formSetNetworkProfileResponse(
	fields setnetworkprofile.ResponseFields,
) setNetworkProfileResponseJSON {
	return setNetworkProfileResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
