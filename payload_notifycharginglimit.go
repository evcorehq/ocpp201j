package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/notifycharginglimit"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of NotifyChargingLimitRequest and NotifyChargingLimitResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionNotifyChargingLimitRequest  = "Messages 1.33.1"
	sectionNotifyChargingLimitResponse = "Messages 1.33.2"
)

// notifyChargingLimitRequestJSON is the JSON form of NotifyChargingLimitRequest
// (Messages 1.33.1).
type notifyChargingLimitRequestJSON struct {
	EvseId           *int32                     `json:"evseId,omitempty"`
	ChargingLimit    chargingLimitTypeJSON      `json:"chargingLimit"`
	ChargingSchedule []chargingScheduleTypeJSON `json:"chargingSchedule,omitempty"`
	CustomData       customDataJSON             `json:"customData,omitempty"`
}

// notifyChargingLimitResponseJSON is the JSON form of
// NotifyChargingLimitResponse (Messages 1.33.2).
type notifyChargingLimitResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeNotifyChargingLimit decodes NotifyChargingLimitRequest and
// NotifyChargingLimitResponse.
func decodeNotifyChargingLimit(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *notifycharginglimit.Request:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyChargingLimitRequest,
			readNotifyChargingLimitRequest,
			notifycharginglimit.NewRequest,
		)
	case *notifycharginglimit.Response:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyChargingLimitResponse,
			readNotifyChargingLimitResponse,
			alwaysValid(notifycharginglimit.NewResponse),
		)
	default:
		return false, nil
	}
}

// readNotifyChargingLimitRequest reads the fields of
// NotifyChargingLimitRequest.
func readNotifyChargingLimitRequest(
	obj *object,
) notifycharginglimit.RequestFields {
	return notifycharginglimit.RequestFields{
		EvseId: optional(obj, "evseId", integer),
		ChargingLimit: required(
			obj,
			"chargingLimit",
			class(
				"ChargingLimitType",
				"Datatypes 2.7",
				readChargingLimitType,
				types.NewChargingLimitType,
			),
		),
		ChargingSchedule: optionalList(
			obj,
			"chargingSchedule",
			list(
				"ChargingScheduleType",
				"0..*",
				class(
					"ChargingScheduleType",
					"Datatypes 2.12",
					readChargingScheduleType,
					types.NewChargingScheduleType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readNotifyChargingLimitResponse reads the fields of
// NotifyChargingLimitResponse.
func readNotifyChargingLimitResponse(
	obj *object,
) notifycharginglimit.ResponseFields {
	return notifycharginglimit.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeNotifyChargingLimit encodes NotifyChargingLimitRequest and
// NotifyChargingLimitResponse.
func encodeNotifyChargingLimit(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case notifycharginglimit.Request:
		return encodeMessage(
			sectionNotifyChargingLimitRequest,
			fieldsNotifyChargingLimitRequest(value),
			notifycharginglimit.NewRequest,
			formNotifyChargingLimitRequest,
		)
	case notifycharginglimit.Response:
		return encodeMessage(
			sectionNotifyChargingLimitResponse,
			fieldsNotifyChargingLimitResponse(value),
			alwaysValid(notifycharginglimit.NewResponse),
			formNotifyChargingLimitResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsNotifyChargingLimitRequest returns the fields of value.
func fieldsNotifyChargingLimitRequest(
	value notifycharginglimit.Request,
) notifycharginglimit.RequestFields {
	return notifycharginglimit.RequestFields{
		EvseId:           value.EvseId(),
		ChargingLimit:    value.ChargingLimit(),
		ChargingSchedule: value.ChargingSchedule(),
		CustomData:       value.CustomData(),
	}
}

// fieldsNotifyChargingLimitResponse returns the fields of value.
func fieldsNotifyChargingLimitResponse(
	value notifycharginglimit.Response,
) notifycharginglimit.ResponseFields {
	return notifycharginglimit.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formNotifyChargingLimitRequest returns the JSON form of the fields of
// NotifyChargingLimitRequest.
func formNotifyChargingLimitRequest(
	fields notifycharginglimit.RequestFields,
) notifyChargingLimitRequestJSON {
	return notifyChargingLimitRequestJSON{
		EvseId:        optionalInteger(fields.EvseId),
		ChargingLimit: encodeChargingLimitType(fields.ChargingLimit),
		ChargingSchedule: listOf(
			fields.ChargingSchedule,
			encodeChargingScheduleType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formNotifyChargingLimitResponse returns the JSON form of the fields of
// NotifyChargingLimitResponse.
func formNotifyChargingLimitResponse(
	fields notifycharginglimit.ResponseFields,
) notifyChargingLimitResponseJSON {
	return notifyChargingLimitResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
