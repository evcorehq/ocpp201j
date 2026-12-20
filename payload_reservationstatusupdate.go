package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/reservationstatusupdate"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of ReservationStatusUpdateRequest and
// ReservationStatusUpdateResponse in OCPP 2.0.1 Part 2.
const (
	sectionReservationStatusUpdateRequest  = "Messages 1.46.1"
	sectionReservationStatusUpdateResponse = "Messages 1.46.2"
)

// reservationStatusUpdateRequestJSON is the JSON form of
// ReservationStatusUpdateRequest (Messages 1.46.1).
type reservationStatusUpdateRequestJSON struct {
	ReservationId           int32          `json:"reservationId"`
	ReservationUpdateStatus string         `json:"reservationUpdateStatus"`
	CustomData              customDataJSON `json:"customData,omitempty"`
}

// reservationStatusUpdateResponseJSON is the JSON form of
// ReservationStatusUpdateResponse (Messages 1.46.2).
type reservationStatusUpdateResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeReservationStatusUpdate decodes ReservationStatusUpdateRequest and
// ReservationStatusUpdateResponse.
func decodeReservationStatusUpdate(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *reservationstatusupdate.Request:
		return true, decodeInto(
			target,
			payload,
			sectionReservationStatusUpdateRequest,
			readReservationStatusUpdateRequest,
			reservationstatusupdate.NewRequest,
		)
	case *reservationstatusupdate.Response:
		return true, decodeInto(
			target,
			payload,
			sectionReservationStatusUpdateResponse,
			readReservationStatusUpdateResponse,
			alwaysValid(reservationstatusupdate.NewResponse),
		)
	default:
		return false, nil
	}
}

// readReservationStatusUpdateRequest reads the fields of
// ReservationStatusUpdateRequest.
func readReservationStatusUpdateRequest(
	obj *object,
) reservationstatusupdate.RequestFields {
	return reservationstatusupdate.RequestFields{
		ReservationId: required(obj, "reservationId", integer),
		ReservationUpdateStatus: required(
			obj,
			"reservationUpdateStatus",
			fromText(
				"ReservationUpdateStatusEnumType",
				types.ParseReservationUpdateStatusEnumType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readReservationStatusUpdateResponse reads the fields of
// ReservationStatusUpdateResponse.
func readReservationStatusUpdateResponse(
	obj *object,
) reservationstatusupdate.ResponseFields {
	return reservationstatusupdate.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeReservationStatusUpdate encodes ReservationStatusUpdateRequest and
// ReservationStatusUpdateResponse.
func encodeReservationStatusUpdate(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case reservationstatusupdate.Request:
		return encodeMessage(
			sectionReservationStatusUpdateRequest,
			fieldsReservationStatusUpdateRequest(value),
			reservationstatusupdate.NewRequest,
			formReservationStatusUpdateRequest,
		)
	case reservationstatusupdate.Response:
		return encodeMessage(
			sectionReservationStatusUpdateResponse,
			fieldsReservationStatusUpdateResponse(value),
			alwaysValid(reservationstatusupdate.NewResponse),
			formReservationStatusUpdateResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsReservationStatusUpdateRequest returns the fields of value.
func fieldsReservationStatusUpdateRequest(
	value reservationstatusupdate.Request,
) reservationstatusupdate.RequestFields {
	return reservationstatusupdate.RequestFields{
		ReservationId:           value.ReservationId(),
		ReservationUpdateStatus: value.ReservationUpdateStatus(),
		CustomData:              value.CustomData(),
	}
}

// fieldsReservationStatusUpdateResponse returns the fields of value.
func fieldsReservationStatusUpdateResponse(
	value reservationstatusupdate.Response,
) reservationstatusupdate.ResponseFields {
	return reservationstatusupdate.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formReservationStatusUpdateRequest returns the JSON form of the fields of
// ReservationStatusUpdateRequest.
func formReservationStatusUpdateRequest(
	fields reservationstatusupdate.RequestFields,
) reservationStatusUpdateRequestJSON {
	return reservationStatusUpdateRequestJSON{
		ReservationId:           integerNumber(fields.ReservationId),
		ReservationUpdateStatus: enum(fields.ReservationUpdateStatus),
		CustomData:              optionalCustomData(fields.CustomData),
	}
}

// formReservationStatusUpdateResponse returns the JSON form of the fields of
// ReservationStatusUpdateResponse.
func formReservationStatusUpdateResponse(
	fields reservationstatusupdate.ResponseFields,
) reservationStatusUpdateResponseJSON {
	return reservationStatusUpdateResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
