package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/bootnotification"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of BootNotificationRequest and BootNotificationResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionBootNotificationRequest  = "Messages 1.2.1"
	sectionBootNotificationResponse = "Messages 1.2.2"
)

// bootNotificationRequestJSON is the JSON form of BootNotificationRequest
// (Messages 1.2.1).
type bootNotificationRequestJSON struct {
	Reason          string                  `json:"reason"`
	ChargingStation chargingStationTypeJSON `json:"chargingStation"`
	CustomData      customDataJSON          `json:"customData,omitempty"`
}

// bootNotificationResponseJSON is the JSON form of BootNotificationResponse
// (Messages 1.2.2).
type bootNotificationResponseJSON struct {
	CurrentTime string              `json:"currentTime"`
	Interval    int32               `json:"interval"`
	Status      string              `json:"status"`
	StatusInfo  *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData  customDataJSON      `json:"customData,omitempty"`
}

// decodeBootNotification decodes BootNotificationRequest and
// BootNotificationResponse.
func decodeBootNotification(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *bootnotification.Request:
		return true, decodeInto(
			target,
			payload,
			sectionBootNotificationRequest,
			readBootNotificationRequest,
			bootnotification.NewRequest,
		)
	case *bootnotification.Response:
		return true, decodeInto(
			target,
			payload,
			sectionBootNotificationResponse,
			readBootNotificationResponse,
			bootnotification.NewResponse,
		)
	default:
		return false, nil
	}
}

// readBootNotificationRequest reads the fields of BootNotificationRequest.
func readBootNotificationRequest(obj *object) bootnotification.RequestFields {
	return bootnotification.RequestFields{
		Reason: required(
			obj,
			"reason",
			fromText("BootReasonEnumType", types.ParseBootReasonEnumType),
		),
		ChargingStation: required(
			obj,
			"chargingStation",
			class(
				"ChargingStationType",
				"Datatypes 2.13",
				readChargingStationType,
				alwaysValid(types.NewChargingStationType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readBootNotificationResponse reads the fields of BootNotificationResponse.
func readBootNotificationResponse(obj *object) bootnotification.ResponseFields {
	return bootnotification.ResponseFields{
		CurrentTime: required(obj, "currentTime", dateTime()),
		Interval:    required(obj, "interval", integer),
		Status: required(
			obj,
			"status",
			fromText(
				"RegistrationStatusEnumType",
				types.ParseRegistrationStatusEnumType,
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

// encodeBootNotification encodes BootNotificationRequest and
// BootNotificationResponse.
func encodeBootNotification(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case bootnotification.Request:
		return encodeMessage(
			sectionBootNotificationRequest,
			fieldsBootNotificationRequest(value),
			bootnotification.NewRequest,
			formBootNotificationRequest,
		)
	case bootnotification.Response:
		return encodeMessage(
			sectionBootNotificationResponse,
			fieldsBootNotificationResponse(value),
			bootnotification.NewResponse,
			formBootNotificationResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsBootNotificationRequest returns the fields of value.
func fieldsBootNotificationRequest(
	value bootnotification.Request,
) bootnotification.RequestFields {
	return bootnotification.RequestFields{
		Reason:          value.Reason(),
		ChargingStation: value.ChargingStation(),
		CustomData:      value.CustomData(),
	}
}

// fieldsBootNotificationResponse returns the fields of value.
func fieldsBootNotificationResponse(
	value bootnotification.Response,
) bootnotification.ResponseFields {
	return bootnotification.ResponseFields{
		CurrentTime: value.CurrentTime(),
		Interval:    value.Interval(),
		Status:      value.Status(),
		StatusInfo:  value.StatusInfo(),
		CustomData:  value.CustomData(),
	}
}

// formBootNotificationRequest returns the JSON form of the fields of
// BootNotificationRequest.
func formBootNotificationRequest(
	fields bootnotification.RequestFields,
) bootNotificationRequestJSON {
	return bootNotificationRequestJSON{
		Reason:          enum(fields.Reason),
		ChargingStation: encodeChargingStationType(fields.ChargingStation),
		CustomData:      optionalCustomData(fields.CustomData),
	}
}

// formBootNotificationResponse returns the JSON form of the fields of
// BootNotificationResponse.
func formBootNotificationResponse(
	fields bootnotification.ResponseFields,
) bootNotificationResponseJSON {
	return bootNotificationResponseJSON{
		CurrentTime: dateTimeText(fields.CurrentTime),
		Interval:    integerNumber(fields.Interval),
		Status:      enum(fields.Status),
		StatusInfo:  optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData:  optionalCustomData(fields.CustomData),
	}
}
