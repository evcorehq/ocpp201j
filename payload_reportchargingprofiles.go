package ocpp201j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp201messages/reportchargingprofiles"
	types "github.com/aasanchez/ocpp201types"
)

// Sections of ReportChargingProfilesRequest and ReportChargingProfilesResponse
// in OCPP 2.0.1 Part 2.
const (
	sectionReportChargingProfilesRequest  = "Messages 1.43.1"
	sectionReportChargingProfilesResponse = "Messages 1.43.2"
)

// reportChargingProfilesRequestJSON is the JSON form of
// ReportChargingProfilesRequest (Messages 1.43.1).
type reportChargingProfilesRequestJSON struct {
	RequestId           int32                     `json:"requestId"`
	ChargingLimitSource string                    `json:"chargingLimitSource"`
	Tbc                 *bool                     `json:"tbc,omitempty"`
	EvseId              int32                     `json:"evseId"`
	ChargingProfile     []chargingProfileTypeJSON `json:"chargingProfile"`
	CustomData          customDataJSON            `json:"customData,omitempty"`
}

// reportChargingProfilesResponseJSON is the JSON form of
// ReportChargingProfilesResponse (Messages 1.43.2).
type reportChargingProfilesResponseJSON struct {
	CustomData customDataJSON `json:"customData,omitempty"`
}

// decodeReportChargingProfiles decodes ReportChargingProfilesRequest and
// ReportChargingProfilesResponse.
func decodeReportChargingProfiles(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *reportchargingprofiles.Request:
		return true, decodeInto(
			target,
			payload,
			sectionReportChargingProfilesRequest,
			readReportChargingProfilesRequest,
			reportchargingprofiles.NewRequest,
		)
	case *reportchargingprofiles.Response:
		return true, decodeInto(
			target,
			payload,
			sectionReportChargingProfilesResponse,
			readReportChargingProfilesResponse,
			alwaysValid(reportchargingprofiles.NewResponse),
		)
	default:
		return false, nil
	}
}

// readReportChargingProfilesRequest reads the fields of
// ReportChargingProfilesRequest.
func readReportChargingProfilesRequest(
	obj *object,
) reportchargingprofiles.RequestFields {
	return reportchargingprofiles.RequestFields{
		RequestId: required(obj, "requestId", integer),
		ChargingLimitSource: required(
			obj,
			"chargingLimitSource",
			fromText(
				"ChargingLimitSourceEnumType",
				types.ParseChargingLimitSourceEnumType,
			),
		),
		Tbc:    optional(obj, "tbc", boolean),
		EvseId: required(obj, "evseId", integer),
		ChargingProfile: required(
			obj,
			"chargingProfile",
			list(
				"ChargingProfileType",
				"1..*",
				class(
					"ChargingProfileType",
					"Datatypes 2.10",
					readChargingProfileType,
					types.NewChargingProfileType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// readReportChargingProfilesResponse reads the fields of
// ReportChargingProfilesResponse.
func readReportChargingProfilesResponse(
	obj *object,
) reportchargingprofiles.ResponseFields {
	return reportchargingprofiles.ResponseFields{
		CustomData: optional(obj, "customData", customData),
	}
}

// encodeReportChargingProfiles encodes ReportChargingProfilesRequest and
// ReportChargingProfilesResponse.
func encodeReportChargingProfiles(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case reportchargingprofiles.Request:
		return encodeMessage(
			sectionReportChargingProfilesRequest,
			fieldsReportChargingProfilesRequest(value),
			reportchargingprofiles.NewRequest,
			formReportChargingProfilesRequest,
		)
	case reportchargingprofiles.Response:
		return encodeMessage(
			sectionReportChargingProfilesResponse,
			fieldsReportChargingProfilesResponse(value),
			alwaysValid(reportchargingprofiles.NewResponse),
			formReportChargingProfilesResponse,
		)
	default:
		return nil, false, nil
	}
}

// fieldsReportChargingProfilesRequest returns the fields of value.
func fieldsReportChargingProfilesRequest(
	value reportchargingprofiles.Request,
) reportchargingprofiles.RequestFields {
	return reportchargingprofiles.RequestFields{
		RequestId:           value.RequestId(),
		ChargingLimitSource: value.ChargingLimitSource(),
		Tbc:                 value.Tbc(),
		EvseId:              value.EvseId(),
		ChargingProfile:     value.ChargingProfile(),
		CustomData:          value.CustomData(),
	}
}

// fieldsReportChargingProfilesResponse returns the fields of value.
func fieldsReportChargingProfilesResponse(
	value reportchargingprofiles.Response,
) reportchargingprofiles.ResponseFields {
	return reportchargingprofiles.ResponseFields{
		CustomData: value.CustomData(),
	}
}

// formReportChargingProfilesRequest returns the JSON form of the fields of
// ReportChargingProfilesRequest.
func formReportChargingProfilesRequest(
	fields reportchargingprofiles.RequestFields,
) reportChargingProfilesRequestJSON {
	return reportChargingProfilesRequestJSON{
		RequestId:           integerNumber(fields.RequestId),
		ChargingLimitSource: enum(fields.ChargingLimitSource),
		Tbc:                 fields.Tbc,
		EvseId:              integerNumber(fields.EvseId),
		ChargingProfile: listOf(
			fields.ChargingProfile,
			encodeChargingProfileType,
		),
		CustomData: optionalCustomData(fields.CustomData),
	}
}

// formReportChargingProfilesResponse returns the JSON form of the fields of
// ReportChargingProfilesResponse.
func formReportChargingProfilesResponse(
	fields reportchargingprofiles.ResponseFields,
) reportChargingProfilesResponseJSON {
	return reportChargingProfilesResponseJSON{
		CustomData: optionalCustomData(fields.CustomData),
	}
}
