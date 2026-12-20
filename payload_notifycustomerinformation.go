package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/notifycustomerinformation"
)

// Sections of NotifyCustomerInformationRequest and
// NotifyCustomerInformationResponse in OCPP 2.0.1 Part 2.
const (
	sectionNotifyCustomerInformationRequest  = "Messages 1.34.1"
	sectionNotifyCustomerInformationResponse = "Messages 1.34.2"
)

// notifyCustomerInformationRequestJSON is the JSON form of
// NotifyCustomerInformationRequest (Messages 1.34.1).
type notifyCustomerInformationRequestJSON struct {
	Data        string         `json:"data"`
	Tbc         *bool          `json:"tbc,omitempty"`
	SeqNo       int32          `json:"seqNo"`
	GeneratedAt string         `json:"generatedAt"`
	RequestId   int32          `json:"requestId"`
	CustomData  customDataJSON `json:"customData,omitempty"`
}

// notifyCustomerInformationResponseJSON is the JSON form of
// NotifyCustomerInformationResponse (Messages 1.34.2).
type notifyCustomerInformationResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeNotifyCustomerInformation decodes NotifyCustomerInformationRequest and
// NotifyCustomerInformationResponse.
func decodeNotifyCustomerInformation(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *notifycustomerinformation.Request:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyCustomerInformationRequest,
			readNotifyCustomerInformationRequest,
			notifycustomerinformation.NewRequest,
		)
	case *notifycustomerinformation.Response:
		return true, decodeInto(
			target,
			payload,
			sectionNotifyCustomerInformationResponse,
			readNotifyCustomerInformationResponse,
			alwaysValid(notifycustomerinformation.NewResponse),
		)
	default:
		return false, nil
	}
}

// readNotifyCustomerInformationRequest reads the fields of
// NotifyCustomerInformationRequest.
func readNotifyCustomerInformationRequest(
	obj *object,
) notifycustomerinformation.RequestFields {
	return notifycustomerinformation.RequestFields{
		Data:        required(obj, "data", string512()),
		Tbc:         optional(obj, "tbc", boolean),
		SeqNo:       required(obj, "seqNo", integer),
		GeneratedAt: required(obj, "generatedAt", dateTime()),
		RequestId:   required(obj, "requestId", integer),
		CustomData:  optional(obj, "customData", customData),
	}
}

// readNotifyCustomerInformationResponse reads the fields of
// NotifyCustomerInformationResponse.
func readNotifyCustomerInformationResponse(
	obj *object,
) notifycustomerinformation.ResponseFields {
	return notifycustomerinformation.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeNotifyCustomerInformation encodes NotifyCustomerInformationRequest and
// NotifyCustomerInformationResponse.
func encodeNotifyCustomerInformation(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case notifycustomerinformation.Request:
		return encodeMessage(
			sectionNotifyCustomerInformationRequest,
			fieldsNotifyCustomerInformationRequest(value),
			notifycustomerinformation.NewRequest,
			formNotifyCustomerInformationRequest,
		)
	case notifycustomerinformation.Response:
		return encodeMessage(
			sectionNotifyCustomerInformationResponse,
			fieldsNotifyCustomerInformationResponse(value),
			alwaysValid(notifycustomerinformation.NewResponse),
			formNotifyCustomerInformationResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsNotifyCustomerInformationRequest returns the fields of value.
func fieldsNotifyCustomerInformationRequest(
	value notifycustomerinformation.Request,
) notifycustomerinformation.RequestFields {
	return notifycustomerinformation.RequestFields{
		Data:        value.Data(),
		Tbc:         value.Tbc(),
		SeqNo:       value.SeqNo(),
		GeneratedAt: value.GeneratedAt(),
		RequestId:   value.RequestId(),
		CustomData:  value.CustomData(),
	}
}

// fieldsNotifyCustomerInformationResponse returns the fields of value.
func fieldsNotifyCustomerInformationResponse(
	value notifycustomerinformation.Response,
) notifycustomerinformation.ResponseFields {
	return notifycustomerinformation.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formNotifyCustomerInformationRequest returns the JSON form of the fields of
// NotifyCustomerInformationRequest.
func formNotifyCustomerInformationRequest(
	fields notifycustomerinformation.RequestFields,
) notifyCustomerInformationRequestJSON {
	return notifyCustomerInformationRequestJSON{
		Data:        text(fields.Data),
		Tbc:         fields.Tbc,
		SeqNo:       integerNumber(fields.SeqNo),
		GeneratedAt: dateTimeText(fields.GeneratedAt),
		RequestId:   integerNumber(fields.RequestId),
		CustomData:  optionalCustomData(fields.CustomData),
	}
}

// formNotifyCustomerInformationResponse returns the JSON form of the fields of
// NotifyCustomerInformationResponse.
func formNotifyCustomerInformationResponse(
	fields notifycustomerinformation.ResponseFields,
) notifyCustomerInformationResponseJSON {
	return notifyCustomerInformationResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
