package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/setmonitoringbase"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of SetMonitoringBaseRequest and SetMonitoringBaseResponse in OCPP
// 2.0.1 Part 2.
const (
	sectionSetMonitoringBaseRequest  = "Messages 1.53.1"
	sectionSetMonitoringBaseResponse = "Messages 1.53.2"
)

// setMonitoringBaseRequestJSON is the JSON form of SetMonitoringBaseRequest
// (Messages 1.53.1).
type setMonitoringBaseRequestJSON struct {
	MonitoringBase string         `json:"monitoringBase"`
	CustomData     customDataJSON `json:"customData,omitempty"`
}

// setMonitoringBaseResponseJSON is the JSON form of SetMonitoringBaseResponse
// (Messages 1.53.2).
type setMonitoringBaseResponseJSON struct {
	Status     string              `json:"status"`
	StatusInfo *statusInfoTypeJSON `json:"statusInfo,omitempty"`
	CustomData customDataJSON      `json:"customData,omitempty"`
}

// decodeSetMonitoringBase decodes SetMonitoringBaseRequest and
// SetMonitoringBaseResponse.
func decodeSetMonitoringBase(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *setmonitoringbase.Request:
		return true, decodeInto(
			target,
			payload,
			sectionSetMonitoringBaseRequest,
			readSetMonitoringBaseRequest,
			setmonitoringbase.NewRequest,
		)
	case *setmonitoringbase.Response:
		return true, decodeInto(
			target,
			payload,
			sectionSetMonitoringBaseResponse,
			readSetMonitoringBaseResponse,
			setmonitoringbase.NewResponse,
		)
	default:
		return false, nil
	}
}

// readSetMonitoringBaseRequest reads the fields of SetMonitoringBaseRequest.
func readSetMonitoringBaseRequest(obj *object) setmonitoringbase.RequestFields {
	return setmonitoringbase.RequestFields{
		MonitoringBase: required(
			obj,
			"monitoringBase",
			fromText(
				"MonitoringBaseEnumType",
				types.ParseMonitoringBaseEnumType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readSetMonitoringBaseResponse reads the fields of SetMonitoringBaseResponse.
func readSetMonitoringBaseResponse(
	obj *object,
) setmonitoringbase.ResponseFields {
	return setmonitoringbase.ResponseFields{
		Status: required(
			obj,
			"status",
			fromText(
				"GenericDeviceModelStatusEnumType",
				types.ParseGenericDeviceModelStatusEnumType,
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

// encodeSetMonitoringBase encodes SetMonitoringBaseRequest and
// SetMonitoringBaseResponse.
func encodeSetMonitoringBase(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case setmonitoringbase.Request:
		return encodeMessage(
			sectionSetMonitoringBaseRequest,
			fieldsSetMonitoringBaseRequest(value),
			setmonitoringbase.NewRequest,
			formSetMonitoringBaseRequest,
		)
	case setmonitoringbase.Response:
		return encodeMessage(
			sectionSetMonitoringBaseResponse,
			fieldsSetMonitoringBaseResponse(value),
			setmonitoringbase.NewResponse,
			formSetMonitoringBaseResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsSetMonitoringBaseRequest returns the fields of value.
func fieldsSetMonitoringBaseRequest(
	value setmonitoringbase.Request,
) setmonitoringbase.RequestFields {
	return setmonitoringbase.RequestFields{
		MonitoringBase: value.MonitoringBase(),
		CustomData:     value.CustomData(),
	}
}

// fieldsSetMonitoringBaseResponse returns the fields of value.
func fieldsSetMonitoringBaseResponse(
	value setmonitoringbase.Response,
) setmonitoringbase.ResponseFields {
	return setmonitoringbase.ResponseFields{
		Status:     value.Status(),
		StatusInfo: value.StatusInfo(),
		CustomData: value.CustomData(),
	}
}

// formSetMonitoringBaseRequest returns the JSON form of the fields of
// SetMonitoringBaseRequest.
func formSetMonitoringBaseRequest(
	fields setmonitoringbase.RequestFields,
) setMonitoringBaseRequestJSON {
	return setMonitoringBaseRequestJSON{
		MonitoringBase: enum(fields.MonitoringBase),
		CustomData:     optionalCustomData(fields.CustomData),
	}
}

// formSetMonitoringBaseResponse returns the JSON form of the fields of
// SetMonitoringBaseResponse.
func formSetMonitoringBaseResponse(
	fields setmonitoringbase.ResponseFields,
) setMonitoringBaseResponseJSON {
	return setMonitoringBaseResponseJSON{
		Status:     enum(fields.Status),
		StatusInfo: optionalClass(fields.StatusInfo, encodeStatusInfoType),
		CustomData: optionalCustomData(fields.CustomData),
	}
}
