package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/metervalues"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of MeterValuesRequest and MeterValuesResponse in OCPP 2.0.1 Part 2.
const (
	sectionMeterValuesRequest  = "Messages 1.32.1"
	sectionMeterValuesResponse = "Messages 1.32.2"
)

// meterValuesRequestJSON is the JSON form of MeterValuesRequest (Messages
// 1.32.1).
type meterValuesRequestJSON struct {
	EvseId     int32                `json:"evseId"`
	MeterValue []meterValueTypeJSON `json:"meterValue"`
	CustomData customDataJSON       `json:"customData,omitempty"`
}

// meterValuesResponseJSON is the JSON form of MeterValuesResponse (Messages
// 1.32.2).
type meterValuesResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeMeterValues decodes MeterValuesRequest and MeterValuesResponse.
func decodeMeterValues(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *metervalues.Request:
		return true, decodeInto(
			target,
			payload,
			sectionMeterValuesRequest,
			readMeterValuesRequest,
			metervalues.NewRequest,
		)
	case *metervalues.Response:
		return true, decodeInto(
			target,
			payload,
			sectionMeterValuesResponse,
			readMeterValuesResponse,
			alwaysValid(metervalues.NewResponse),
		)
	default:
		return false, nil
	}
}

// readMeterValuesRequest reads the fields of MeterValuesRequest.
func readMeterValuesRequest(obj *object) metervalues.RequestFields {
	return metervalues.RequestFields{
		EvseId: required(obj, "evseId", integer),
		MeterValue: required(
			obj,
			"meterValue",
			list(
				"MeterValueType",
				"1..*",
				class(
					"MeterValueType",
					"Datatypes 2.32",
					readMeterValueType,
					types.NewMeterValueType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readMeterValuesResponse reads the fields of MeterValuesResponse.
func readMeterValuesResponse(obj *object) metervalues.ResponseFields {
	return metervalues.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeMeterValues encodes MeterValuesRequest and MeterValuesResponse.
func encodeMeterValues(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case metervalues.Request:
		return encodeMessage(
			sectionMeterValuesRequest,
			fieldsMeterValuesRequest(value),
			metervalues.NewRequest,
			formMeterValuesRequest,
		)
	case metervalues.Response:
		return encodeMessage(
			sectionMeterValuesResponse,
			fieldsMeterValuesResponse(value),
			alwaysValid(metervalues.NewResponse),
			formMeterValuesResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsMeterValuesRequest returns the fields of value.
func fieldsMeterValuesRequest(
	value metervalues.Request,
) metervalues.RequestFields {
	return metervalues.RequestFields{
		EvseId:     value.EvseId(),
		MeterValue: value.MeterValue(),
		CustomData: value.CustomData(),
	}
}

// fieldsMeterValuesResponse returns the fields of value.
func fieldsMeterValuesResponse(
	value metervalues.Response,
) metervalues.ResponseFields {
	return metervalues.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formMeterValuesRequest returns the JSON form of the fields of
// MeterValuesRequest.
func formMeterValuesRequest(
	fields metervalues.RequestFields,
) meterValuesRequestJSON {
	return meterValuesRequestJSON{
		EvseId:     integerNumber(fields.EvseId),
		MeterValue: listOf(fields.MeterValue, encodeMeterValueType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formMeterValuesResponse returns the JSON form of the fields of
// MeterValuesResponse.
func formMeterValuesResponse(
	fields metervalues.ResponseFields,
) meterValuesResponseJSON {
	return meterValuesResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
