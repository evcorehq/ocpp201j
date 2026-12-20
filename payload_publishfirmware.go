package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/publishfirmware"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of PublishFirmwareRequest and PublishFirmwareResponse in OCPP 2.0.1
// Part 2.
const (
	sectionPublishFirmwareRequest  = "Messages 1.41.1"
	sectionPublishFirmwareResponse = "Messages 1.41.2"
)

// publishFirmwareRequestJSON is the JSON form of PublishFirmwareRequest
// (Messages 1.41.1).
type publishFirmwareRequestJSON struct {
	Location      string         `json:"location"`
	Retries       *int32         `json:"retries,omitempty"`
	Checksum      string         `json:"checksum"`
	RequestId     int32          `json:"requestId"`
	RetryInterval *int32         `json:"retryInterval,omitempty"`
	CustomData    customDataJSON `json:"customData,omitempty"`
}

// publishFirmwareResponseJSON is the JSON form of PublishFirmwareResponse
// (Messages 1.41.2).
type publishFirmwareResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodePublishFirmware decodes PublishFirmwareRequest and
// PublishFirmwareResponse.
func decodePublishFirmware(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *publishfirmware.Request:
		return true, decodeInto(
			target,
			payload,
			sectionPublishFirmwareRequest,
			readPublishFirmwareRequest,
			alwaysValid(publishfirmware.NewRequest),
		)
	case *publishfirmware.Response:
		return true, decodeInto(
			target,
			payload,
			sectionPublishFirmwareResponse,
			readPublishFirmwareResponse,
			publishfirmware.NewResponse,
		)
	default:
		return false, nil
	}
}

// readPublishFirmwareRequest reads the fields of PublishFirmwareRequest.
func readPublishFirmwareRequest(obj *object) publishfirmware.RequestFields {
	return publishfirmware.RequestFields{
		Location:      required(obj, "location", string512()),
		Retries:       optional(obj, "retries", integer),
		Checksum:      required(obj, "checksum", identifierString32()),
		RequestId:     required(obj, "requestId", integer),
		RetryInterval: optional(obj, "retryInterval", integer),
		CustomData:    optional(obj, "customData", customData),
	}
}

// readPublishFirmwareResponse reads the fields of PublishFirmwareResponse.
func readPublishFirmwareResponse(obj *object) publishfirmware.ResponseFields {
	return publishfirmware.ResponseFields{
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

// encodePublishFirmware encodes PublishFirmwareRequest and
// PublishFirmwareResponse.
func encodePublishFirmware(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case publishfirmware.Request:
		return encodeMessage(
			sectionPublishFirmwareRequest,
			fieldsPublishFirmwareRequest(value),
			alwaysValid(publishfirmware.NewRequest),
			formPublishFirmwareRequest,
		)
	case publishfirmware.Response:
		return encodeMessage(
			sectionPublishFirmwareResponse,
			fieldsPublishFirmwareResponse(value),
			publishfirmware.NewResponse,
			formPublishFirmwareResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsPublishFirmwareRequest returns the fields of value.
func fieldsPublishFirmwareRequest(
	value publishfirmware.Request,
) publishfirmware.RequestFields {
	return publishfirmware.RequestFields{
		Location:      value.Location(),
		Retries:       value.Retries(),
		Checksum:      value.Checksum(),
		RequestId:     value.RequestId(),
		RetryInterval: value.RetryInterval(),
		CustomData:    value.CustomData(),
	}
}

// fieldsPublishFirmwareResponse returns the fields of value.
func fieldsPublishFirmwareResponse(
	value publishfirmware.Response,
) publishfirmware.ResponseFields {
	return publishfirmware.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formPublishFirmwareRequest returns the JSON form of the fields of
// PublishFirmwareRequest.
func formPublishFirmwareRequest(
	fields publishfirmware.RequestFields,
) publishFirmwareRequestJSON {
	return publishFirmwareRequestJSON{
		Location:      text(fields.Location),
		Retries:       optionalInteger(fields.Retries),
		Checksum:      text(fields.Checksum),
		RequestId:     integerNumber(fields.RequestId),
		RetryInterval: optionalInteger(fields.RetryInterval),
		CustomData:    optionalCustomData(fields.CustomData),
	}
}

// formPublishFirmwareResponse returns the JSON form of the fields of
// PublishFirmwareResponse.
func formPublishFirmwareResponse(
	fields publishfirmware.ResponseFields,
) publishFirmwareResponseJSON {
	return publishFirmwareResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
