package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/notifyevchargingschedule"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of NotifyEVChargingScheduleRequest and
// NotifyEVChargingScheduleResponse in OCPP 2.0.1 Part 2.
const (
	sectionNotifyEVChargingScheduleRequest  = "Messages 1.37.1"
	sectionNotifyEVChargingScheduleResponse = "Messages 1.37.2"
)

// notifyEVChargingScheduleRequestJSON is the JSON form of
// NotifyEVChargingScheduleRequest (Messages 1.37.1).
type notifyEVChargingScheduleRequestJSON struct {
	TimeBase         string                   `json:"timeBase"`
	EvseId           int32                    `json:"evseId"`
	ChargingSchedule chargingScheduleTypeJSON `json:"chargingSchedule"`
	CustomData       customDataJSON           `json:"customData,omitempty"`
}

// notifyEVChargingScheduleResponseJSON is the JSON form of
// NotifyEVChargingScheduleResponse (Messages 1.37.2).
type notifyEVChargingScheduleResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeNotifyEVChargingSchedule decodes NotifyEVChargingScheduleRequest and
// NotifyEVChargingScheduleResponse.
func decodeNotifyEVChargingSchedule(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *notifyevchargingschedule.Request:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyEVChargingScheduleRequest,
			readNotifyEVChargingScheduleRequest,
			notifyevchargingschedule.NewRequest,
		)
	case *notifyevchargingschedule.Response:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyEVChargingScheduleResponse,
			readNotifyEVChargingScheduleResponse,
			notifyevchargingschedule.NewResponse,
		)
	default:
		return false, nil
	}
}

// readNotifyEVChargingScheduleRequest reads the fields of
// NotifyEVChargingScheduleRequest.
func readNotifyEVChargingScheduleRequest(
	obj *object,
) notifyevchargingschedule.RequestFields {
	return notifyevchargingschedule.RequestFields{
		TimeBase: required(obj, "timeBase", dateTime()),
		EvseId:   required(obj, "evseId", integer),
		ChargingSchedule: required(
			obj,
			"chargingSchedule",
			class(
				"ChargingScheduleType",
				"Datatypes 2.12",
				readChargingScheduleType,
				types.NewChargingScheduleType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readNotifyEVChargingScheduleResponse reads the fields of
// NotifyEVChargingScheduleResponse.
func readNotifyEVChargingScheduleResponse(
	obj *object,
) notifyevchargingschedule.ResponseFields {
	return notifyevchargingschedule.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText("GenericStatusEnumType", types.ParseGenericStatusEnumType),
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

// encodeNotifyEVChargingSchedule encodes NotifyEVChargingScheduleRequest and
// NotifyEVChargingScheduleResponse.
func encodeNotifyEVChargingSchedule(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case notifyevchargingschedule.Request:
		return encodeMessage(
			sectionNotifyEVChargingScheduleRequest,
			fieldsNotifyEVChargingScheduleRequest(value),
			notifyevchargingschedule.NewRequest,
			formNotifyEVChargingScheduleRequest,
		)
	case notifyevchargingschedule.Response:
		return encodeMessage(
			sectionNotifyEVChargingScheduleResponse,
			fieldsNotifyEVChargingScheduleResponse(value),
			notifyevchargingschedule.NewResponse,
			formNotifyEVChargingScheduleResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsNotifyEVChargingScheduleRequest returns the fields of value.
func fieldsNotifyEVChargingScheduleRequest(
	value notifyevchargingschedule.Request,
) notifyevchargingschedule.RequestFields {
	return notifyevchargingschedule.RequestFields{
		TimeBase:         value.TimeBase(),
		EvseId:           value.EvseId(),
		ChargingSchedule: value.ChargingSchedule(),
		CustomData:       value.CustomData(),
	}
}

// fieldsNotifyEVChargingScheduleResponse returns the fields of value.
func fieldsNotifyEVChargingScheduleResponse(
	value notifyevchargingschedule.Response,
) notifyevchargingschedule.ResponseFields {
	return notifyevchargingschedule.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formNotifyEVChargingScheduleRequest returns the JSON form of the fields of
// NotifyEVChargingScheduleRequest.
func formNotifyEVChargingScheduleRequest(
	fields notifyevchargingschedule.RequestFields,
) notifyEVChargingScheduleRequestJSON {
	return notifyEVChargingScheduleRequestJSON{
		TimeBase:         dateTimeText(fields.TimeBase),
		EvseId:           integerNumber(fields.EvseId),
		ChargingSchedule: encodeChargingScheduleType(fields.ChargingSchedule),
		CustomData:       optionalCustomData(fields.CustomData),
	}
}

// formNotifyEVChargingScheduleResponse returns the JSON form of the fields of
// NotifyEVChargingScheduleResponse.
func formNotifyEVChargingScheduleResponse(
	fields notifyevchargingschedule.ResponseFields,
) notifyEVChargingScheduleResponseJSON {
	return notifyEVChargingScheduleResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
