package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/notifyevchargingneeds"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of NotifyEVChargingNeedsRequest and NotifyEVChargingNeedsResponse in
// OCPP 2.0.1 Part 2.
const (
	sectionNotifyEVChargingNeedsRequest  = "Messages 1.36.1"
	sectionNotifyEVChargingNeedsResponse = "Messages 1.36.2"
)

// notifyEVChargingNeedsRequestJSON is the JSON form of
// NotifyEVChargingNeedsRequest (Messages 1.36.1).
type notifyEVChargingNeedsRequestJSON struct {
	MaxScheduleTuples *int32                `json:"maxScheduleTuples,omitempty"`
	EvseId            int32                 `json:"evseId"`
	ChargingNeeds     chargingNeedsTypeJSON `json:"chargingNeeds"`
	CustomData        customDataJSON        `json:"customData,omitempty"`
}

// notifyEVChargingNeedsResponseJSON is the JSON form of
// NotifyEVChargingNeedsResponse (Messages 1.36.2).
type notifyEVChargingNeedsResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeNotifyEVChargingNeeds decodes NotifyEVChargingNeedsRequest and
// NotifyEVChargingNeedsResponse.
func decodeNotifyEVChargingNeeds(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *notifyevchargingneeds.Request:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyEVChargingNeedsRequest,
			readNotifyEVChargingNeedsRequest,
			notifyevchargingneeds.NewRequest,
		)
	case *notifyevchargingneeds.Response:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyEVChargingNeedsResponse,
			readNotifyEVChargingNeedsResponse,
			notifyevchargingneeds.NewResponse,
		)
	default:
		return false, nil
	}
}

// readNotifyEVChargingNeedsRequest reads the fields of
// NotifyEVChargingNeedsRequest.
func readNotifyEVChargingNeedsRequest(
	obj *object,
) notifyevchargingneeds.RequestFields {
	return notifyevchargingneeds.RequestFields{
		MaxScheduleTuples: optional(obj, "maxScheduleTuples", integer),
		EvseId:            required(obj, "evseId", integer),
		ChargingNeeds: required(
			obj,
			"chargingNeeds",
			class(
				"ChargingNeedsType",
				"Datatypes 2.8",
				readChargingNeedsType,
				types.NewChargingNeedsType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readNotifyEVChargingNeedsResponse reads the fields of
// NotifyEVChargingNeedsResponse.
func readNotifyEVChargingNeedsResponse(
	obj *object,
) notifyevchargingneeds.ResponseFields {
	return notifyevchargingneeds.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"NotifyEVChargingNeedsStatusEnumType",
				types.ParseNotifyEVChargingNeedsStatusEnumType,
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

// encodeNotifyEVChargingNeeds encodes NotifyEVChargingNeedsRequest and
// NotifyEVChargingNeedsResponse.
func encodeNotifyEVChargingNeeds(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case notifyevchargingneeds.Request:
		return encodeMessage(
			sectionNotifyEVChargingNeedsRequest,
			fieldsNotifyEVChargingNeedsRequest(value),
			notifyevchargingneeds.NewRequest,
			formNotifyEVChargingNeedsRequest,
		)
	case notifyevchargingneeds.Response:
		return encodeMessage(
			sectionNotifyEVChargingNeedsResponse,
			fieldsNotifyEVChargingNeedsResponse(value),
			notifyevchargingneeds.NewResponse,
			formNotifyEVChargingNeedsResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsNotifyEVChargingNeedsRequest returns the fields of value.
func fieldsNotifyEVChargingNeedsRequest(
	value notifyevchargingneeds.Request,
) notifyevchargingneeds.RequestFields {
	return notifyevchargingneeds.RequestFields{
		MaxScheduleTuples: value.MaxScheduleTuples(),
		EvseId:            value.EvseId(),
		ChargingNeeds:     value.ChargingNeeds(),
		CustomData:        value.CustomData(),
	}
}

// fieldsNotifyEVChargingNeedsResponse returns the fields of value.
func fieldsNotifyEVChargingNeedsResponse(
	value notifyevchargingneeds.Response,
) notifyevchargingneeds.ResponseFields {
	return notifyevchargingneeds.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formNotifyEVChargingNeedsRequest returns the JSON form of the fields of
// NotifyEVChargingNeedsRequest.
func formNotifyEVChargingNeedsRequest(
	fields notifyevchargingneeds.RequestFields,
) notifyEVChargingNeedsRequestJSON {
	return notifyEVChargingNeedsRequestJSON{
		MaxScheduleTuples: optionalInteger(fields.MaxScheduleTuples),
		EvseId:            integerNumber(fields.EvseId),
		ChargingNeeds:     encodeChargingNeedsType(fields.ChargingNeeds),
		CustomData:        optionalCustomData(fields.CustomData),
	}
}

// formNotifyEVChargingNeedsResponse returns the JSON form of the fields of
// NotifyEVChargingNeedsResponse.
func formNotifyEVChargingNeedsResponse(
	fields notifyevchargingneeds.ResponseFields,
) notifyEVChargingNeedsResponseJSON {
	return notifyEVChargingNeedsResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
