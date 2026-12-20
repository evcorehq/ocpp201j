package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/getcompositeschedule"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of GetCompositeScheduleRequest and GetCompositeScheduleResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionGetCompositeScheduleRequest  = "Messages 1.20.1"
	sectionGetCompositeScheduleResponse = "Messages 1.20.2"
)

// getCompositeScheduleRequestJSON is the JSON form of
// GetCompositeScheduleRequest (Messages 1.20.1).
type getCompositeScheduleRequestJSON struct {
	Duration         int32          `json:"duration"`
	ChargingRateUnit *string        `json:"chargingRateUnit,omitempty"`
	EvseId           int32          `json:"evseId"`
	CustomData       customDataJSON `json:"customData,omitempty"`
}

// getCompositeScheduleResponseJSON is the JSON form of
// GetCompositeScheduleResponse (Messages 1.20.2).
type getCompositeScheduleResponseJSON struct {
	Status     string                     `json:"status"`
	Schedule   *compositeScheduleTypeJSON `json:"schedule,omitempty"`
	StatusInfo *statusInfoTypeJSON        `json:"statusInfo,omitempty"`
	CustomData customDataJSON             `json:"customData,omitempty"`
}

// decodeGetCompositeSchedule decodes GetCompositeScheduleRequest and
// GetCompositeScheduleResponse.
func decodeGetCompositeSchedule(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *getcompositeschedule.Request:
		return true, decodeInto(
			target,
			payload,
			sectionGetCompositeScheduleRequest,
			readGetCompositeScheduleRequest,
			getcompositeschedule.NewRequest,
		)
	case *getcompositeschedule.Response:
		return true, decodeInto(
			target,
			payload,
			sectionGetCompositeScheduleResponse,
			readGetCompositeScheduleResponse,
			getcompositeschedule.NewResponse,
		)
	default:
		return false, nil
	}
}

// readGetCompositeScheduleRequest reads the fields of
// GetCompositeScheduleRequest.
func readGetCompositeScheduleRequest(
	obj *object,
) getcompositeschedule.RequestFields {
	return getcompositeschedule.RequestFields{
		Duration: required(obj, "duration", integer),
		ChargingRateUnit: optional(
			obj,
			"chargingRateUnit",
			fromText(
				"ChargingRateUnitEnumType",
				types.ParseChargingRateUnitEnumType,
			),
		),
		EvseId:     required(obj, "evseId", integer),
		CustomData: optional(obj, "customData", customData),
	}
}

// readGetCompositeScheduleResponse reads the fields of
// GetCompositeScheduleResponse.
func readGetCompositeScheduleResponse(
	obj *object,
) getcompositeschedule.ResponseFields {
	return getcompositeschedule.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText("GenericStatusEnumType", types.ParseGenericStatusEnumType),
		),
		Schedule: optional(
			obj,
			"schedule",
			class(
				"CompositeScheduleType",
				"Datatypes 2.18",
				readCompositeScheduleType,
				types.NewCompositeScheduleType,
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

// encodeGetCompositeSchedule encodes GetCompositeScheduleRequest and
// GetCompositeScheduleResponse.
func encodeGetCompositeSchedule(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getcompositeschedule.Request:
		return encodeMessage(
			sectionGetCompositeScheduleRequest,
			fieldsGetCompositeScheduleRequest(value),
			getcompositeschedule.NewRequest,
			formGetCompositeScheduleRequest,
		)
	case getcompositeschedule.Response:
		return encodeMessage(
			sectionGetCompositeScheduleResponse,
			fieldsGetCompositeScheduleResponse(value),
			getcompositeschedule.NewResponse,
			formGetCompositeScheduleResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsGetCompositeScheduleRequest returns the fields of value.
func fieldsGetCompositeScheduleRequest(
	value getcompositeschedule.Request,
) getcompositeschedule.RequestFields {
	return getcompositeschedule.RequestFields{
		Duration:         value.Duration(),
		ChargingRateUnit: value.ChargingRateUnit(),
		EvseId:           value.EvseId(),
		CustomData:       value.CustomData(),
	}
}

// fieldsGetCompositeScheduleResponse returns the fields of value.
func fieldsGetCompositeScheduleResponse(
	value getcompositeschedule.Response,
) getcompositeschedule.ResponseFields {
	return getcompositeschedule.ResponseFields{
		Status:     value.Status(),
		Schedule:   value.Schedule(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formGetCompositeScheduleRequest returns the JSON form of the fields of
// GetCompositeScheduleRequest.
func formGetCompositeScheduleRequest(
	fields getcompositeschedule.RequestFields,
) getCompositeScheduleRequestJSON {
	return getCompositeScheduleRequestJSON{
		Duration:         integerNumber(fields.Duration),
		ChargingRateUnit: optionalEnum(fields.ChargingRateUnit),
		EvseId:           integerNumber(fields.EvseId),
		CustomData:       optionalCustomData(fields.CustomData),
	}
}

// formGetCompositeScheduleResponse returns the JSON form of the fields of
// GetCompositeScheduleResponse.
func formGetCompositeScheduleResponse(
	fields getcompositeschedule.ResponseFields,
) getCompositeScheduleResponseJSON {
	return getCompositeScheduleResponseJSON{
		Status:     enum(fields.Status),
		Schedule:   optionalClass(fields.Schedule, encodeCompositeScheduleType),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
