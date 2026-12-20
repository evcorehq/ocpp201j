package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/getlog"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of GetLogRequest and GetLogResponse in OCPP 2.0.1 Part 2.
const (
	sectionGetLogRequest  = "Messages 1.24.1"
	sectionGetLogResponse = "Messages 1.24.2"
)

// getLogRequestJSON is the JSON form of GetLogRequest (Messages 1.24.1).
type getLogRequestJSON struct {
	LogType       string                `json:"logType"`
	RequestId     int32                 `json:"requestId"`
	Retries       *int32                `json:"retries,omitempty"`
	RetryInterval *int32                `json:"retryInterval,omitempty"`
	Log           logParametersTypeJSON `json:"log"`
	CustomData    customDataJSON        `json:"customData,omitempty"`
}

// getLogResponseJSON is the JSON form of GetLogResponse (Messages 1.24.2).
type getLogResponseJSON struct {
	Status     string              `json:"status"`
	Filename   *string             `json:"filename,omitempty"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeGetLog decodes GetLogRequest and GetLogResponse.
func decodeGetLog(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *getlog.Request:
		return true, decodeInto(
			target,
			payload,
			sectionGetLogRequest,
			readGetLogRequest,
			getlog.NewRequest,
		)
	case *getlog.Response:
		return true, decodeInto(
			target,
			payload,
			sectionGetLogResponse,
			readGetLogResponse,
			getlog.NewResponse,
		)
	default:
		return false, nil
	}
}

// readGetLogRequest reads the fields of GetLogRequest.
func readGetLogRequest(obj *object) getlog.RequestFields {
	return getlog.RequestFields{
		LogType: required(
			obj,
			"logType",
			fromText("LogEnumType", types.ParseLogEnumType),
		),
		RequestId:     required(obj, "requestId", integer),
		Retries:       optional(obj, "retries", integer),
		RetryInterval: optional(obj, "retryInterval", integer),
		Log: required(
			obj,
			"log",
			class(
				"LogParametersType",
				"Datatypes 2.29",
				readLogParametersType,
				alwaysValid(types.NewLogParametersType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readGetLogResponse reads the fields of GetLogResponse.
func readGetLogResponse(obj *object) getlog.ResponseFields {
	return getlog.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText("LogStatusEnumType", types.ParseLogStatusEnumType),
		),
		Filename: optional(obj, "filename", string255()),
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

// encodeGetLog encodes GetLogRequest and GetLogResponse.
func encodeGetLog(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getlog.Request:
		return encodeMessage(
			sectionGetLogRequest,
			fieldsGetLogRequest(value),
			getlog.NewRequest,
			formGetLogRequest,
		)
	case getlog.Response:
		return encodeMessage(
			sectionGetLogResponse,
			fieldsGetLogResponse(value),
			getlog.NewResponse,
			formGetLogResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsGetLogRequest returns the fields of value.
func fieldsGetLogRequest(value getlog.Request) getlog.RequestFields {
	return getlog.RequestFields{
		LogType:       value.LogType(),
		RequestId:     value.RequestId(),
		Retries:       value.Retries(),
		RetryInterval: value.RetryInterval(),
		Log:           value.Log(),
		CustomData:    value.CustomData(),
	}
}

// fieldsGetLogResponse returns the fields of value.
func fieldsGetLogResponse(value getlog.Response) getlog.ResponseFields {
	return getlog.ResponseFields{
		Status:     value.Status(),
		Filename:   value.Filename(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formGetLogRequest returns the JSON form of the fields of GetLogRequest.
func formGetLogRequest(fields getlog.RequestFields) getLogRequestJSON {
	return getLogRequestJSON{
		LogType:       enum(fields.LogType),
		RequestId:     integerNumber(fields.RequestId),
		Retries:       optionalInteger(fields.Retries),
		RetryInterval: optionalInteger(fields.RetryInterval),
		Log:           encodeLogParametersType(fields.Log),
		CustomData:    optionalCustomData(fields.CustomData),
	}
}

// formGetLogResponse returns the JSON form of the fields of GetLogResponse.
func formGetLogResponse(fields getlog.ResponseFields) getLogResponseJSON {
	return getLogResponseJSON{
		Status:     enum(fields.Status),
		Filename:   optionalText(fields.Filename),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
