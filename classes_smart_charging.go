package ocpp201j

import (
	types "github.com/aasanchez/ocpp201types"
)

// readACChargingParametersType reads the fields of a ACChargingParametersType.
func readACChargingParametersType(
	obj *object,
) types.ACChargingParametersTypeFields {
	return types.ACChargingParametersTypeFields{
		EnergyAmount: required(obj, "energyAmount", integer),
		EvMinCurrent: required(obj, "evMinCurrent", integer),
		EvMaxCurrent: required(obj, "evMaxCurrent", integer),
		EvMaxVoltage: required(obj, "evMaxVoltage", integer),
		CustomData:   optional(obj, "customData", customData),
	}
}

// acChargingParametersTypeJSON is the JSON form of ACChargingParametersType
// (Datatypes 2.1).
type acChargingParametersTypeJSON struct {
	EnergyAmount int32          `json:"energyAmount"`
	EvMinCurrent int32          `json:"evMinCurrent"`
	EvMaxCurrent int32          `json:"evMaxCurrent"`
	EvMaxVoltage int32          `json:"evMaxVoltage"`
	CustomData   customDataJSON `json:"customData,omitempty"`
}

// encodeACChargingParametersType returns the JSON form of value.
func encodeACChargingParametersType(
	value types.ACChargingParametersType,
) acChargingParametersTypeJSON {
	return acChargingParametersTypeJSON{
		EnergyAmount: integerNumber(value.EnergyAmount()),
		EvMinCurrent: integerNumber(value.EvMinCurrent()),
		EvMaxCurrent: integerNumber(value.EvMaxCurrent()),
		EvMaxVoltage: integerNumber(value.EvMaxVoltage()),
		CustomData:   optionalCustomData(value.CustomData()),
	}
}

// readChargingLimitType reads the fields of a ChargingLimitType.
func readChargingLimitType(obj *object) types.ChargingLimitTypeFields {
	return types.ChargingLimitTypeFields{
		ChargingLimitSource: required(
			obj,
			"chargingLimitSource",
			fromText(
				"ChargingLimitSourceEnumType",
				types.ParseChargingLimitSourceEnumType,
			),
		),
		IsGridCritical: optional(obj, "isGridCritical", boolean),
		CustomData:     optional(obj, "customData", customData),
	}
}

// chargingLimitTypeJSON is the JSON form of ChargingLimitType (Datatypes 2.7).
type chargingLimitTypeJSON struct {
	ChargingLimitSource string         `json:"chargingLimitSource"`
	IsGridCritical      *bool          `json:"isGridCritical,omitempty"`
	CustomData          customDataJSON `json:"customData,omitempty"`
}

// encodeChargingLimitType returns the JSON form of value.
func encodeChargingLimitType(
	value types.ChargingLimitType,
) chargingLimitTypeJSON {
	return chargingLimitTypeJSON{
		ChargingLimitSource: enum(value.ChargingLimitSource()),
		IsGridCritical:      value.IsGridCritical(),
		CustomData:          optionalCustomData(value.CustomData()),
	}
}

// readChargingNeedsType reads the fields of a ChargingNeedsType.
func readChargingNeedsType(obj *object) types.ChargingNeedsTypeFields {
	return types.ChargingNeedsTypeFields{
		RequestedEnergyTransfer: required(
			obj,
			"requestedEnergyTransfer",
			fromText(
				"EnergyTransferModeEnumType",
				types.ParseEnergyTransferModeEnumType,
			),
		),
		DepartureTime: optional(obj, "departureTime", dateTime()),
		AcChargingParameters: optional(
			obj,
			"acChargingParameters",
			class(
				"ACChargingParametersType",
				"Datatypes 2.1",
				readACChargingParametersType,
				alwaysValid(types.NewACChargingParametersType),
			),
		),
		DcChargingParameters: optional(
			obj,
			"dcChargingParameters",
			class(
				"DCChargingParametersType",
				"Datatypes 2.21",
				readDCChargingParametersType,
				types.NewDCChargingParametersType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// chargingNeedsTypeJSON is the JSON form of ChargingNeedsType (Datatypes 2.8).
type chargingNeedsTypeJSON struct {
	RequestedEnergyTransfer string                        `json:"requestedEnergyTransfer"`
	DepartureTime           *string                       `json:"departureTime,omitempty"`
	AcChargingParameters    *acChargingParametersTypeJSON `json:"acChargingParameters,omitempty"`
	DcChargingParameters    *dcChargingParametersTypeJSON `json:"dcChargingParameters,omitempty"`
	CustomData              customDataJSON                `json:"customData,omitempty"`
}

// encodeChargingNeedsType returns the JSON form of value.
func encodeChargingNeedsType(
	value types.ChargingNeedsType,
) chargingNeedsTypeJSON {
	return chargingNeedsTypeJSON{
		RequestedEnergyTransfer: enum(value.RequestedEnergyTransfer()),
		DepartureTime:           optionalDateTime(value.DepartureTime()),
		AcChargingParameters: optionalClass(
			value.AcChargingParameters(),
			encodeACChargingParametersType,
		),
		DcChargingParameters: optionalClass(
			value.DcChargingParameters(),
			encodeDCChargingParametersType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readChargingProfileCriterionType reads the fields of a
// ChargingProfileCriterionType.
func readChargingProfileCriterionType(
	obj *object,
) types.ChargingProfileCriterionTypeFields {
	return types.ChargingProfileCriterionTypeFields{
		ChargingProfilePurpose: optional(
			obj,
			"chargingProfilePurpose",
			fromText(
				"ChargingProfilePurposeEnumType",
				types.ParseChargingProfilePurposeEnumType,
			),
		),
		StackLevel: optional(obj, "stackLevel", integer),
		ChargingProfileId: optionalList(
			obj,
			"chargingProfileId",
			list("integer", "0..*", integer),
		),
		ChargingLimitSource: optionalList(
			obj,
			"chargingLimitSource",
			list(
				"ChargingLimitSourceEnumType",
				"0..4",
				fromText(
					"ChargingLimitSourceEnumType",
					types.ParseChargingLimitSourceEnumType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// chargingProfileCriterionTypeJSON is the JSON form of
// ChargingProfileCriterionType (Datatypes 2.9).
type chargingProfileCriterionTypeJSON struct {
	ChargingProfilePurpose *string        `json:"chargingProfilePurpose,omitempty"`
	StackLevel             *int32         `json:"stackLevel,omitempty"`
	ChargingProfileId      []int32        `json:"chargingProfileId,omitempty"`
	ChargingLimitSource    []string       `json:"chargingLimitSource,omitempty"`
	CustomData             customDataJSON `json:"customData,omitempty"`
}

// encodeChargingProfileCriterionType returns the JSON form of value.
func encodeChargingProfileCriterionType(
	value types.ChargingProfileCriterionType,
) chargingProfileCriterionTypeJSON {
	return chargingProfileCriterionTypeJSON{
		ChargingProfilePurpose: optionalEnum(value.ChargingProfilePurpose()),
		StackLevel:             optionalInteger(value.StackLevel()),
		ChargingProfileId: listOf(
			value.ChargingProfileId(),
			integerNumber,
		),
		ChargingLimitSource: listOf(
			value.ChargingLimitSource(),
			enum[types.ChargingLimitSourceEnumType],
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readClearChargingProfileType reads the fields of a ClearChargingProfileType.
func readClearChargingProfileType(
	obj *object,
) types.ClearChargingProfileTypeFields {
	return types.ClearChargingProfileTypeFields{
		EvseId: optional(obj, "evseId", integer),
		ChargingProfilePurpose: optional(
			obj,
			"chargingProfilePurpose",
			fromText(
				"ChargingProfilePurposeEnumType",
				types.ParseChargingProfilePurposeEnumType,
			),
		),
		StackLevel: optional(obj, "stackLevel", integer),
		CustomData: optional(obj, "customData", customData),
	}
}

// clearChargingProfileTypeJSON is the JSON form of ClearChargingProfileType
// (Datatypes 2.14).
type clearChargingProfileTypeJSON struct {
	EvseId                 *int32         `json:"evseId,omitempty"`
	ChargingProfilePurpose *string        `json:"chargingProfilePurpose,omitempty"`
	StackLevel             *int32         `json:"stackLevel,omitempty"`
	CustomData             customDataJSON `json:"customData,omitempty"`
}

// encodeClearChargingProfileType returns the JSON form of value.
func encodeClearChargingProfileType(
	value types.ClearChargingProfileType,
) clearChargingProfileTypeJSON {
	return clearChargingProfileTypeJSON{
		EvseId:                 optionalInteger(value.EvseId()),
		ChargingProfilePurpose: optionalEnum(value.ChargingProfilePurpose()),
		StackLevel:             optionalInteger(value.StackLevel()),
		CustomData:             optionalCustomData(value.CustomData()),
	}
}

// readCompositeScheduleType reads the fields of a CompositeScheduleType.
func readCompositeScheduleType(obj *object) types.CompositeScheduleTypeFields {
	return types.CompositeScheduleTypeFields{
		EvseId:        required(obj, "evseId", integer),
		Duration:      required(obj, "duration", integer),
		ScheduleStart: required(obj, "scheduleStart", dateTime()),
		ChargingRateUnit: required(
			obj,
			"chargingRateUnit",
			fromText(
				"ChargingRateUnitEnumType",
				types.ParseChargingRateUnitEnumType,
			),
		),
		ChargingSchedulePeriod: required(
			obj,
			"chargingSchedulePeriod",
			list(
				"ChargingSchedulePeriodType",
				"1..*",
				class(
					"ChargingSchedulePeriodType",
					"Datatypes 2.11",
					readChargingSchedulePeriodType,
					types.NewChargingSchedulePeriodType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// compositeScheduleTypeJSON is the JSON form of CompositeScheduleType
// (Datatypes 2.18).
type compositeScheduleTypeJSON struct {
	EvseId                 int32                            `json:"evseId"`
	Duration               int32                            `json:"duration"`
	ScheduleStart          string                           `json:"scheduleStart"`
	ChargingRateUnit       string                           `json:"chargingRateUnit"`
	ChargingSchedulePeriod []chargingSchedulePeriodTypeJSON `json:"chargingSchedulePeriod"`
	CustomData             customDataJSON                   `json:"customData,omitempty"`
}

// encodeCompositeScheduleType returns the JSON form of value.
func encodeCompositeScheduleType(
	value types.CompositeScheduleType,
) compositeScheduleTypeJSON {
	return compositeScheduleTypeJSON{
		EvseId:           integerNumber(value.EvseId()),
		Duration:         integerNumber(value.Duration()),
		ScheduleStart:    dateTimeText(value.ScheduleStart()),
		ChargingRateUnit: enum(value.ChargingRateUnit()),
		ChargingSchedulePeriod: listOf(
			value.ChargingSchedulePeriod(),
			encodeChargingSchedulePeriodType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readDCChargingParametersType reads the fields of a DCChargingParametersType.
func readDCChargingParametersType(
	obj *object,
) types.DCChargingParametersTypeFields {
	return types.DCChargingParametersTypeFields{
		EvMaxCurrent:     required(obj, "evMaxCurrent", integer),
		EvMaxVoltage:     required(obj, "evMaxVoltage", integer),
		EnergyAmount:     optional(obj, "energyAmount", integer),
		EvMaxPower:       optional(obj, "evMaxPower", integer),
		StateOfCharge:    optional(obj, "stateOfCharge", integer),
		EvEnergyCapacity: optional(obj, "evEnergyCapacity", integer),
		FullSoC:          optional(obj, "fullSoC", integer),
		BulkSoC:          optional(obj, "bulkSoC", integer),
		CustomData:       optional(obj, "customData", customData),
	}
}

// dcChargingParametersTypeJSON is the JSON form of DCChargingParametersType
// (Datatypes 2.21).
type dcChargingParametersTypeJSON struct {
	EvMaxCurrent     int32          `json:"evMaxCurrent"`
	EvMaxVoltage     int32          `json:"evMaxVoltage"`
	EnergyAmount     *int32         `json:"energyAmount,omitempty"`
	EvMaxPower       *int32         `json:"evMaxPower,omitempty"`
	StateOfCharge    *int32         `json:"stateOfCharge,omitempty"`
	EvEnergyCapacity *int32         `json:"evEnergyCapacity,omitempty"`
	FullSoC          *int32         `json:"fullSoC,omitempty"`
	BulkSoC          *int32         `json:"bulkSoC,omitempty"`
	CustomData       customDataJSON `json:"customData,omitempty"`
}

// encodeDCChargingParametersType returns the JSON form of value.
func encodeDCChargingParametersType(
	value types.DCChargingParametersType,
) dcChargingParametersTypeJSON {
	return dcChargingParametersTypeJSON{
		EvMaxCurrent:     integerNumber(value.EvMaxCurrent()),
		EvMaxVoltage:     integerNumber(value.EvMaxVoltage()),
		EnergyAmount:     optionalInteger(value.EnergyAmount()),
		EvMaxPower:       optionalInteger(value.EvMaxPower()),
		StateOfCharge:    optionalInteger(value.StateOfCharge()),
		EvEnergyCapacity: optionalInteger(value.EvEnergyCapacity()),
		FullSoC:          optionalInteger(value.FullSoC()),
		BulkSoC:          optionalInteger(value.BulkSoC()),
		CustomData:       optionalCustomData(value.CustomData()),
	}
}
