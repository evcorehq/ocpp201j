package ocpp201j

import (
	"encoding/json"

	"github.com/evcorehq/ocpp201messages/datatransfer"
	types "github.com/evcorehq/ocpp201types"
)

// Sections of DataTransferRequest and DataTransferResponse in OCPP 2.0.1 Part
// 2.
const (
	sectionDataTransferRequest  = "Messages 1.13.1"
	sectionDataTransferResponse = "Messages 1.13.2"
)

// dataTransferRequestJSON is the JSON form of DataTransferRequest (Messages
// 1.13.1).
type dataTransferRequestJSON struct {
	MessageId  *string        `json:"messageId,omitempty"`
	Data       anyJSON        `json:"data,omitempty"`
	VendorId   string         `json:"vendorId"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// dataTransferResponseJSON is the JSON form of DataTransferResponse (Messages
// 1.13.2).
type dataTransferResponseJSON struct {
	Status     string              `json:"status"`
	Data       anyJSON             `json:"data,omitempty"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeDataTransfer decodes DataTransferRequest and DataTransferResponse.
func decodeDataTransfer(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *datatransfer.Request:
		return true, decodeInto(
			target,
			payload,
			sectionDataTransferRequest,
			readDataTransferRequest,
			alwaysValid(datatransfer.NewRequest),
		)
	case *datatransfer.Response:
		return true, decodeInto(
			target,
			payload,
			sectionDataTransferResponse,
			readDataTransferResponse,
			datatransfer.NewResponse,
		)
	default:
		return false, nil
	}
}

// readDataTransferRequest reads the fields of DataTransferRequest.
func readDataTransferRequest(obj *object) datatransfer.RequestFields {
	return datatransfer.RequestFields{
		MessageId:  optional(obj, "messageId", string50()),
		Data:       optionalAny(obj, "data"),
		VendorId:   required(obj, "vendorId", string255()),
		CustomData: optional(obj, "customData", customData),
	}
}

// readDataTransferResponse reads the fields of DataTransferResponse.
func readDataTransferResponse(obj *object) datatransfer.ResponseFields {
	return datatransfer.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"DataTransferStatusEnumType",
				types.ParseDataTransferStatusEnumType,
			),
		),
		Data: optionalAny(obj, "data"),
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

// encodeDataTransfer encodes DataTransferRequest and DataTransferResponse.
func encodeDataTransfer(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case datatransfer.Request:
		return encodeMessage(
			sectionDataTransferRequest,
			fieldsDataTransferRequest(value),
			alwaysValid(datatransfer.NewRequest),
			formDataTransferRequest,
		)
	case datatransfer.Response:
		return encodeMessage(
			sectionDataTransferResponse,
			fieldsDataTransferResponse(value),
			datatransfer.NewResponse,
			formDataTransferResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsDataTransferRequest returns the fields of value.
func fieldsDataTransferRequest(
	value datatransfer.Request,
) datatransfer.RequestFields {
	return datatransfer.RequestFields{
		MessageId:  value.MessageId(),
		Data:       value.Data(),
		VendorId:   value.VendorId(),
		CustomData: value.CustomData(),
	}
}

// fieldsDataTransferResponse returns the fields of value.
func fieldsDataTransferResponse(
	value datatransfer.Response,
) datatransfer.ResponseFields {
	return datatransfer.ResponseFields{
		Status:     value.Status(),
		Data:       value.Data(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formDataTransferRequest returns the JSON form of the fields of
// DataTransferRequest.
func formDataTransferRequest(
	fields datatransfer.RequestFields,
) dataTransferRequestJSON {
	return dataTransferRequestJSON{
		MessageId:  optionalText(fields.MessageId),
		Data:       optionalAnyJSON(fields.Data),
		VendorId:   text(fields.VendorId),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formDataTransferResponse returns the JSON form of the fields of
// DataTransferResponse.
func formDataTransferResponse(
	fields datatransfer.ResponseFields,
) dataTransferResponseJSON {
	return dataTransferResponseJSON{
		Status:     enum(fields.Status),
		Data:       optionalAnyJSON(fields.Data),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
