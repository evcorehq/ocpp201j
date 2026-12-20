package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/changeavailability"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of ChangeAvailabilityRequest and ChangeAvailabilityResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionChangeAvailabilityRequest  = "Messages 1.5.1"
	sectionChangeAvailabilityResponse = "Messages 1.5.2"
)

// changeAvailabilityRequestJSON is the JSON form of ChangeAvailabilityRequest
// (Messages 1.5.1).
type changeAvailabilityRequestJSON struct {
	OperationalStatus string         `json:"operationalStatus"`
	Evse              *evseTypeJSON  `json:"evse,omitempty"`
	CustomData        customDataJSON `json:"customData,omitempty"`
}

// changeAvailabilityResponseJSON is the JSON form of ChangeAvailabilityResponse
// (Messages 1.5.2).
type changeAvailabilityResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeChangeAvailability decodes ChangeAvailabilityRequest and
// ChangeAvailabilityResponse.
func decodeChangeAvailability(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *changeavailability.Request:
		return true, decodeInto(
			target,
			payload,
			sectionChangeAvailabilityRequest,
			readChangeAvailabilityRequest,
			changeavailability.NewRequest,
		)
	case *changeavailability.Response:
		return true, decodeInto(
			target,
			payload,
			sectionChangeAvailabilityResponse,
			readChangeAvailabilityResponse,
			changeavailability.NewResponse,
		)
	default:
		return false, nil
	}
}

// readChangeAvailabilityRequest reads the fields of ChangeAvailabilityRequest.
func readChangeAvailabilityRequest(
	obj *object,
) changeavailability.RequestFields {
	return changeavailability.RequestFields{
		OperationalStatus: required(
			obj,
			"operationalStatus",
			fromText(
				"OperationalStatusEnumType",
				types.ParseOperationalStatusEnumType,
			),
		),
		Evse: optional(
			obj,
			"evse",
			class(
				"EVSEType",
				"Datatypes 2.23",
				readEVSEType,
				types.NewEVSEType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readChangeAvailabilityResponse reads the fields of
// ChangeAvailabilityResponse.
func readChangeAvailabilityResponse(
	obj *object,
) changeavailability.ResponseFields {
	return changeavailability.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"ChangeAvailabilityStatusEnumType",
				types.ParseChangeAvailabilityStatusEnumType,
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

// encodeChangeAvailability encodes ChangeAvailabilityRequest and
// ChangeAvailabilityResponse.
func encodeChangeAvailability(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case changeavailability.Request:
		return encodeMessage(
			sectionChangeAvailabilityRequest,
			fieldsChangeAvailabilityRequest(value),
			changeavailability.NewRequest,
			formChangeAvailabilityRequest,
		)
	case changeavailability.Response:
		return encodeMessage(
			sectionChangeAvailabilityResponse,
			fieldsChangeAvailabilityResponse(value),
			changeavailability.NewResponse,
			formChangeAvailabilityResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsChangeAvailabilityRequest returns the fields of value.
func fieldsChangeAvailabilityRequest(
	value changeavailability.Request,
) changeavailability.RequestFields {
	return changeavailability.RequestFields{
		OperationalStatus: value.OperationalStatus(),
		Evse:              value.Evse(),
		CustomData:        value.CustomData(),
	}
}

// fieldsChangeAvailabilityResponse returns the fields of value.
func fieldsChangeAvailabilityResponse(
	value changeavailability.Response,
) changeavailability.ResponseFields {
	return changeavailability.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formChangeAvailabilityRequest returns the JSON form of the fields of
// ChangeAvailabilityRequest.
func formChangeAvailabilityRequest(
	fields changeavailability.RequestFields,
) changeAvailabilityRequestJSON {
	return changeAvailabilityRequestJSON{
		OperationalStatus: enum(fields.OperationalStatus),
		Evse:              optionalClass(fields.Evse, encodeEVSEType),
		CustomData:        optionalCustomData(fields.CustomData),
	}
}

// formChangeAvailabilityResponse returns the JSON form of the fields of
// ChangeAvailabilityResponse.
func formChangeAvailabilityResponse(
	fields changeavailability.ResponseFields,
) changeAvailabilityResponseJSON {
	return changeAvailabilityResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
