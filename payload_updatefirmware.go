package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/updatefirmware"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of UpdateFirmwareRequest and UpdateFirmwareResponse in OCPP 2.0.1
// Part 2.
const (
	sectionUpdateFirmwareRequest  = "Messages 1.64.1"
	sectionUpdateFirmwareResponse = "Messages 1.64.2"
)

// updateFirmwareRequestJSON is the JSON form of UpdateFirmwareRequest (Messages
// 1.64.1).
type updateFirmwareRequestJSON struct {
	Retries       *int32           `json:"retries,omitempty"`
	RetryInterval *int32           `json:"retryInterval,omitempty"`
	RequestId     int32            `json:"requestId"`
	Firmware      firmwareTypeJSON `json:"firmware"`
	CustomData    customDataJSON   `json:"customData,omitempty"`
}

// updateFirmwareResponseJSON is the JSON form of UpdateFirmwareResponse
// (Messages 1.64.2).
type updateFirmwareResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeUpdateFirmware decodes UpdateFirmwareRequest and
// UpdateFirmwareResponse.
func decodeUpdateFirmware(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *updatefirmware.Request:
		return true, decodeInto(
			target,
			payload,
			sectionUpdateFirmwareRequest,
			readUpdateFirmwareRequest,
			alwaysValid(updatefirmware.NewRequest),
		)
	case *updatefirmware.Response:
		return true, decodeInto(
			target,
			payload,
			sectionUpdateFirmwareResponse,
			readUpdateFirmwareResponse,
			updatefirmware.NewResponse,
		)
	default:
		return false, nil
	}
}

// readUpdateFirmwareRequest reads the fields of UpdateFirmwareRequest.
func readUpdateFirmwareRequest(obj *object) updatefirmware.RequestFields {
	return updatefirmware.RequestFields{
		Retries:       optional(obj, "retries", integer),
		RetryInterval: optional(obj, "retryInterval", integer),
		RequestId:     required(obj, "requestId", integer),
		Firmware: required(
			obj,
			"firmware",
			class(
				"FirmwareType",
				"Datatypes 2.24",
				readFirmwareType,
				alwaysValid(types.NewFirmwareType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readUpdateFirmwareResponse reads the fields of UpdateFirmwareResponse.
func readUpdateFirmwareResponse(obj *object) updatefirmware.ResponseFields {
	return updatefirmware.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"UpdateFirmwareStatusEnumType",
				types.ParseUpdateFirmwareStatusEnumType,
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

// encodeUpdateFirmware encodes UpdateFirmwareRequest and
// UpdateFirmwareResponse.
func encodeUpdateFirmware(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case updatefirmware.Request:
		return encodeMessage(
			sectionUpdateFirmwareRequest,
			fieldsUpdateFirmwareRequest(value),
			alwaysValid(updatefirmware.NewRequest),
			formUpdateFirmwareRequest,
		)
	case updatefirmware.Response:
		return encodeMessage(
			sectionUpdateFirmwareResponse,
			fieldsUpdateFirmwareResponse(value),
			updatefirmware.NewResponse,
			formUpdateFirmwareResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsUpdateFirmwareRequest returns the fields of value.
func fieldsUpdateFirmwareRequest(
	value updatefirmware.Request,
) updatefirmware.RequestFields {
	return updatefirmware.RequestFields{
		Retries:       value.Retries(),
		RetryInterval: value.RetryInterval(),
		RequestId:     value.RequestId(),
		Firmware:      value.Firmware(),
		CustomData:    value.CustomData(),
	}
}

// fieldsUpdateFirmwareResponse returns the fields of value.
func fieldsUpdateFirmwareResponse(
	value updatefirmware.Response,
) updatefirmware.ResponseFields {
	return updatefirmware.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formUpdateFirmwareRequest returns the JSON form of the fields of
// UpdateFirmwareRequest.
func formUpdateFirmwareRequest(
	fields updatefirmware.RequestFields,
) updateFirmwareRequestJSON {
	return updateFirmwareRequestJSON{
		Retries:       optionalInteger(fields.Retries),
		RetryInterval: optionalInteger(fields.RetryInterval),
		RequestId:     integerNumber(fields.RequestId),
		Firmware:      encodeFirmwareType(fields.Firmware),
		CustomData:    optionalCustomData(fields.CustomData),
	}
}

// formUpdateFirmwareResponse returns the JSON form of the fields of
// UpdateFirmwareResponse.
func formUpdateFirmwareResponse(
	fields updatefirmware.ResponseFields,
) updateFirmwareResponseJSON {
	return updateFirmwareResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
