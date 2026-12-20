package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/cancelreservation"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of CancelReservationRequest and CancelReservationResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionCancelReservationRequest  = "Messages 1.3.1"
	sectionCancelReservationResponse = "Messages 1.3.2"
)

// cancelReservationRequestJSON is the JSON form of CancelReservationRequest
// (Messages 1.3.1).
type cancelReservationRequestJSON struct {
	ReservationId int32          `json:"reservationId"`
	CustomData    customDataJSON `json:"customData,omitempty"`
}

// cancelReservationResponseJSON is the JSON form of CancelReservationResponse
// (Messages 1.3.2).
type cancelReservationResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeCancelReservation decodes CancelReservationRequest and
// CancelReservationResponse.
func decodeCancelReservation(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *cancelreservation.Request:
		return true, decodeInto(
			target,
			payload,
			sectionCancelReservationRequest,
			readCancelReservationRequest,
			alwaysValid(cancelreservation.NewRequest),
		)
	case *cancelreservation.Response:
		return true, decodeInto(
			target,
			payload,
			sectionCancelReservationResponse,
			readCancelReservationResponse,
			cancelreservation.NewResponse,
		)
	default:
		return false, nil
	}
}

// readCancelReservationRequest reads the fields of CancelReservationRequest.
func readCancelReservationRequest(obj *object) cancelreservation.RequestFields {
	return cancelreservation.RequestFields{
		ReservationId: required(obj, "reservationId", integer),
		CustomData:    optional(obj, "customData", customData),
	}
}

// readCancelReservationResponse reads the fields of CancelReservationResponse.
func readCancelReservationResponse(
	obj *object,
) cancelreservation.ResponseFields {
	return cancelreservation.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"CancelReservationStatusEnumType",
				types.ParseCancelReservationStatusEnumType,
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

// encodeCancelReservation encodes CancelReservationRequest and
// CancelReservationResponse.
func encodeCancelReservation(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case cancelreservation.Request:
		return encodeMessage(
			sectionCancelReservationRequest,
			fieldsCancelReservationRequest(value),
			alwaysValid(cancelreservation.NewRequest),
			formCancelReservationRequest,
		)
	case cancelreservation.Response:
		return encodeMessage(
			sectionCancelReservationResponse,
			fieldsCancelReservationResponse(value),
			cancelreservation.NewResponse,
			formCancelReservationResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsCancelReservationRequest returns the fields of value.
func fieldsCancelReservationRequest(
	value cancelreservation.Request,
) cancelreservation.RequestFields {
	return cancelreservation.RequestFields{
		ReservationId: value.ReservationId(),
		CustomData:    value.CustomData(),
	}
}

// fieldsCancelReservationResponse returns the fields of value.
func fieldsCancelReservationResponse(
	value cancelreservation.Response,
) cancelreservation.ResponseFields {
	return cancelreservation.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formCancelReservationRequest returns the JSON form of the fields of
// CancelReservationRequest.
func formCancelReservationRequest(
	fields cancelreservation.RequestFields,
) cancelReservationRequestJSON {
	return cancelReservationRequestJSON{
		ReservationId: integerNumber(fields.ReservationId),
		CustomData:    optionalCustomData(fields.CustomData),
	}
}

// formCancelReservationResponse returns the JSON form of the fields of
// CancelReservationResponse.
func formCancelReservationResponse(
	fields cancelreservation.ResponseFields,
) cancelReservationResponseJSON {
	return cancelReservationResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
