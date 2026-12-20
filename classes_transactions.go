package ocpp201j

import (
	"encoding/json"

	types "github.com/aasanchez/ocpp201types"
)

// readChargingProfileType reads the fields of a ChargingProfileType.
func readChargingProfileType(obj *object) types.ChargingProfileTypeFields {
	return types.ChargingProfileTypeFields{
		Id:         required(obj, "id", integer),
		StackLevel: required(obj, "stackLevel", integer),
		ChargingProfilePurpose: required(
			obj,
			"chargingProfilePurpose",
			fromText(
				"ChargingProfilePurposeEnumType",
				types.ParseChargingProfilePurposeEnumType,
			),
		),
		ChargingProfileKind: required(
			obj,
			"chargingProfileKind",
			fromText(
				"ChargingProfileKindEnumType",
				types.ParseChargingProfileKindEnumType,
			),
		),
		RecurrencyKind: optional(
			obj,
			"recurrencyKind",
			fromText(
				"RecurrencyKindEnumType",
				types.ParseRecurrencyKindEnumType,
			),
		),
		ValidFrom: optional(obj, "validFrom", dateTime()),
		ValidTo:   optional(obj, "validTo", dateTime()),
		TransactionId: optional(
			obj,
			"transactionId",
			identifierString36(),
		),
		ChargingSchedule: required(
			obj,
			"chargingSchedule",
			list(
				"ChargingScheduleType",
				"1..3",
				class(
					"ChargingScheduleType",
					"Datatypes 2.12",
					readChargingScheduleType,
					types.NewChargingScheduleType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// chargingProfileTypeJSON is the JSON form of ChargingProfileType (Datatypes
// 2.10).
type chargingProfileTypeJSON struct {
	Id                     int32                      `json:"id"`
	StackLevel             int32                      `json:"stackLevel"`
	ChargingProfilePurpose string                     `json:"chargingProfilePurpose"`
	ChargingProfileKind    string                     `json:"chargingProfileKind"`
	RecurrencyKind         *string                    `json:"recurrencyKind,omitempty"`
	ValidFrom              *string                    `json:"validFrom,omitempty"`
	ValidTo                *string                    `json:"validTo,omitempty"`
	TransactionId          *string                    `json:"transactionId,omitempty"`
	ChargingSchedule       []chargingScheduleTypeJSON `json:"chargingSchedule"`
	CustomData             customDataJSON             `json:"customData,omitempty"`
}

// encodeChargingProfileType returns the JSON form of value.
func encodeChargingProfileType(
	value types.ChargingProfileType,
) chargingProfileTypeJSON {
	return chargingProfileTypeJSON{
		Id:                     integerNumber(value.Id()),
		StackLevel:             integerNumber(value.StackLevel()),
		ChargingProfilePurpose: enum(value.ChargingProfilePurpose()),
		ChargingProfileKind:    enum(value.ChargingProfileKind()),
		RecurrencyKind:         optionalEnum(value.RecurrencyKind()),
		ValidFrom:              optionalDateTime(value.ValidFrom()),
		ValidTo:                optionalDateTime(value.ValidTo()),
		TransactionId:          optionalText(value.TransactionId()),
		ChargingSchedule: listOf(
			value.ChargingSchedule(),
			encodeChargingScheduleType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readChargingSchedulePeriodType reads the fields of a
// ChargingSchedulePeriodType.
func readChargingSchedulePeriodType(
	obj *object,
) types.ChargingSchedulePeriodTypeFields {
	return types.ChargingSchedulePeriodTypeFields{
		StartPeriod:  required(obj, "startPeriod", integer),
		Limit:        required(obj, "limit", decimal),
		NumberPhases: optional(obj, "numberPhases", integer),
		PhaseToUse:   optional(obj, "phaseToUse", integer),
		CustomData:   optional(obj, "customData", customData),
	}
}

// chargingSchedulePeriodTypeJSON is the JSON form of ChargingSchedulePeriodType
// (Datatypes 2.11).
type chargingSchedulePeriodTypeJSON struct {
	StartPeriod  int32          `json:"startPeriod"`
	Limit        json.Number    `json:"limit"`
	NumberPhases *int32         `json:"numberPhases,omitempty"`
	PhaseToUse   *int32         `json:"phaseToUse,omitempty"`
	CustomData   customDataJSON `json:"customData,omitempty"`
}

// encodeChargingSchedulePeriodType returns the JSON form of value.
func encodeChargingSchedulePeriodType(
	value types.ChargingSchedulePeriodType,
) chargingSchedulePeriodTypeJSON {
	return chargingSchedulePeriodTypeJSON{
		StartPeriod:  integerNumber(value.StartPeriod()),
		Limit:        decimalNumber(value.Limit()),
		NumberPhases: optionalInteger(value.NumberPhases()),
		PhaseToUse:   optionalInteger(value.PhaseToUse()),
		CustomData:   optionalCustomData(value.CustomData()),
	}
}

// readChargingScheduleType reads the fields of a ChargingScheduleType.
func readChargingScheduleType(obj *object) types.ChargingScheduleTypeFields {
	return types.ChargingScheduleTypeFields{
		Id:            required(obj, "id", integer),
		StartSchedule: optional(obj, "startSchedule", dateTime()),
		Duration:      optional(obj, "duration", integer),
		ChargingRateUnit: required(
			obj,
			"chargingRateUnit",
			fromText(
				"ChargingRateUnitEnumType",
				types.ParseChargingRateUnitEnumType,
			),
		),
		MinChargingRate: optional(obj, "minChargingRate", decimal),
		ChargingSchedulePeriod: required(
			obj,
			"chargingSchedulePeriod",
			list(
				"ChargingSchedulePeriodType",
				"1..1024",
				class(
					"ChargingSchedulePeriodType",
					"Datatypes 2.11",
					readChargingSchedulePeriodType,
					types.NewChargingSchedulePeriodType,
				),
			),
		),
		SalesTariff: optional(
			obj,
			"salesTariff",
			class(
				"SalesTariffType",
				"Datatypes 2.40",
				readSalesTariffType,
				types.NewSalesTariffType,
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// chargingScheduleTypeJSON is the JSON form of ChargingScheduleType (Datatypes
// 2.12).
type chargingScheduleTypeJSON struct {
	Id                     int32                            `json:"id"`
	StartSchedule          *string                          `json:"startSchedule,omitempty"`
	Duration               *int32                           `json:"duration,omitempty"`
	ChargingRateUnit       string                           `json:"chargingRateUnit"`
	MinChargingRate        *json.Number                     `json:"minChargingRate,omitempty"`
	ChargingSchedulePeriod []chargingSchedulePeriodTypeJSON `json:"chargingSchedulePeriod"`
	SalesTariff            *salesTariffTypeJSON             `json:"salesTariff,omitempty"`
	CustomData             customDataJSON                   `json:"customData,omitempty"`
}

// encodeChargingScheduleType returns the JSON form of value.
func encodeChargingScheduleType(
	value types.ChargingScheduleType,
) chargingScheduleTypeJSON {
	return chargingScheduleTypeJSON{
		Id:               integerNumber(value.Id()),
		StartSchedule:    optionalDateTime(value.StartSchedule()),
		Duration:         optionalInteger(value.Duration()),
		ChargingRateUnit: enum(value.ChargingRateUnit()),
		MinChargingRate:  optionalDecimal(value.MinChargingRate()),
		ChargingSchedulePeriod: listOf(
			value.ChargingSchedulePeriod(),
			encodeChargingSchedulePeriodType,
		),
		SalesTariff: optionalClass(
			value.SalesTariff(),
			encodeSalesTariffType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readConsumptionCostType reads the fields of a ConsumptionCostType.
func readConsumptionCostType(obj *object) types.ConsumptionCostTypeFields {
	return types.ConsumptionCostTypeFields{
		StartValue: required(obj, "startValue", decimal),
		Cost: required(
			obj,
			"cost",
			list(
				"CostType",
				"1..3",
				class(
					"CostType",
					"Datatypes 2.20",
					readCostType,
					types.NewCostType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// consumptionCostTypeJSON is the JSON form of ConsumptionCostType (Datatypes
// 2.19).
type consumptionCostTypeJSON struct {
	StartValue json.Number    `json:"startValue"`
	Cost       []costTypeJSON `json:"cost"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// encodeConsumptionCostType returns the JSON form of value.
func encodeConsumptionCostType(
	value types.ConsumptionCostType,
) consumptionCostTypeJSON {
	return consumptionCostTypeJSON{
		StartValue: decimalNumber(value.StartValue()),
		Cost:       listOf(value.Cost(), encodeCostType),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readCostType reads the fields of a CostType.
func readCostType(obj *object) types.CostTypeFields {
	return types.CostTypeFields{
		CostKind: required(
			obj,
			"costKind",
			fromText("CostKindEnumType", types.ParseCostKindEnumType),
		),
		Amount:           required(obj, "amount", integer),
		AmountMultiplier: optional(obj, "amountMultiplier", integer),
		CustomData:       optional(obj, "customData", customData),
	}
}

// costTypeJSON is the JSON form of CostType (Datatypes 2.20).
type costTypeJSON struct {
	CostKind         string         `json:"costKind"`
	Amount           int32          `json:"amount"`
	AmountMultiplier *int32         `json:"amountMultiplier,omitempty"`
	CustomData       customDataJSON `json:"customData,omitempty"`
}

// encodeCostType returns the JSON form of value.
func encodeCostType(value types.CostType) costTypeJSON {
	return costTypeJSON{
		CostKind:         enum(value.CostKind()),
		Amount:           integerNumber(value.Amount()),
		AmountMultiplier: optionalInteger(value.AmountMultiplier()),
		CustomData:       optionalCustomData(value.CustomData()),
	}
}

// readMeterValueType reads the fields of a MeterValueType.
func readMeterValueType(obj *object) types.MeterValueTypeFields {
	return types.MeterValueTypeFields{
		Timestamp: required(obj, "timestamp", dateTime()),
		SampledValue: required(
			obj,
			"sampledValue",
			list(
				"SampledValueType",
				"1..*",
				class(
					"SampledValueType",
					"Datatypes 2.41",
					readSampledValueType,
					types.NewSampledValueType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// meterValueTypeJSON is the JSON form of MeterValueType (Datatypes 2.32).
type meterValueTypeJSON struct {
	Timestamp    string                 `json:"timestamp"`
	SampledValue []sampledValueTypeJSON `json:"sampledValue"`
	CustomData   customDataJSON         `json:"customData,omitempty"`
}

// encodeMeterValueType returns the JSON form of value.
func encodeMeterValueType(value types.MeterValueType) meterValueTypeJSON {
	return meterValueTypeJSON{
		Timestamp:    dateTimeText(value.Timestamp()),
		SampledValue: listOf(value.SampledValue(), encodeSampledValueType),
		CustomData:   optionalCustomData(value.CustomData()),
	}
}

// readRelativeTimeIntervalType reads the fields of a RelativeTimeIntervalType.
func readRelativeTimeIntervalType(
	obj *object,
) types.RelativeTimeIntervalTypeFields {
	return types.RelativeTimeIntervalTypeFields{
		Start:      required(obj, "start", integer),
		Duration:   optional(obj, "duration", integer),
		CustomData: optional(obj, "customData", customData),
	}
}

// relativeTimeIntervalTypeJSON is the JSON form of RelativeTimeIntervalType
// (Datatypes 2.37).
type relativeTimeIntervalTypeJSON struct {
	Start      int32          `json:"start"`
	Duration   *int32         `json:"duration,omitempty"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// encodeRelativeTimeIntervalType returns the JSON form of value.
func encodeRelativeTimeIntervalType(
	value types.RelativeTimeIntervalType,
) relativeTimeIntervalTypeJSON {
	return relativeTimeIntervalTypeJSON{
		Start:      integerNumber(value.Start()),
		Duration:   optionalInteger(value.Duration()),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readSalesTariffEntryType reads the fields of a SalesTariffEntryType.
func readSalesTariffEntryType(obj *object) types.SalesTariffEntryTypeFields {
	return types.SalesTariffEntryTypeFields{
		EPriceLevel: optional(obj, "ePriceLevel", integer),
		RelativeTimeInterval: required(
			obj,
			"relativeTimeInterval",
			class(
				"RelativeTimeIntervalType",
				"Datatypes 2.37",
				readRelativeTimeIntervalType,
				alwaysValid(types.NewRelativeTimeIntervalType),
			),
		),
		ConsumptionCost: optionalList(
			obj,
			"consumptionCost",
			list(
				"ConsumptionCostType",
				"0..3",
				class(
					"ConsumptionCostType",
					"Datatypes 2.19",
					readConsumptionCostType,
					types.NewConsumptionCostType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// salesTariffEntryTypeJSON is the JSON form of SalesTariffEntryType (Datatypes
// 2.39).
type salesTariffEntryTypeJSON struct {
	EPriceLevel          *int32                       `json:"ePriceLevel,omitempty"`
	RelativeTimeInterval relativeTimeIntervalTypeJSON `json:"relativeTimeInterval"`
	ConsumptionCost      []consumptionCostTypeJSON    `json:"consumptionCost,omitempty"`
	CustomData           customDataJSON               `json:"customData,omitempty"`
}

// encodeSalesTariffEntryType returns the JSON form of value.
func encodeSalesTariffEntryType(
	value types.SalesTariffEntryType,
) salesTariffEntryTypeJSON {
	return salesTariffEntryTypeJSON{
		EPriceLevel: optionalInteger(value.EPriceLevel()),
		RelativeTimeInterval: encodeRelativeTimeIntervalType(
			value.RelativeTimeInterval(),
		),
		ConsumptionCost: listOf(
			value.ConsumptionCost(),
			encodeConsumptionCostType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readSalesTariffType reads the fields of a SalesTariffType.
func readSalesTariffType(obj *object) types.SalesTariffTypeFields {
	return types.SalesTariffTypeFields{
		Id: required(obj, "id", integer),
		SalesTariffDescription: optional(
			obj,
			"salesTariffDescription",
			string32(),
		),
		NumEPriceLevels: optional(obj, "numEPriceLevels", integer),
		SalesTariffEntry: required(
			obj,
			"salesTariffEntry",
			list(
				"SalesTariffEntryType",
				"1..1024",
				class(
					"SalesTariffEntryType",
					"Datatypes 2.39",
					readSalesTariffEntryType,
					types.NewSalesTariffEntryType,
				),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// salesTariffTypeJSON is the JSON form of SalesTariffType (Datatypes 2.40).
type salesTariffTypeJSON struct {
	Id                     int32                      `json:"id"`
	SalesTariffDescription *string                    `json:"salesTariffDescription,omitempty"`
	NumEPriceLevels        *int32                     `json:"numEPriceLevels,omitempty"`
	SalesTariffEntry       []salesTariffEntryTypeJSON `json:"salesTariffEntry"`
	CustomData             customDataJSON             `json:"customData,omitempty"`
}

// encodeSalesTariffType returns the JSON form of value.
func encodeSalesTariffType(value types.SalesTariffType) salesTariffTypeJSON {
	return salesTariffTypeJSON{
		Id:                     integerNumber(value.Id()),
		SalesTariffDescription: optionalText(value.SalesTariffDescription()),
		NumEPriceLevels:        optionalInteger(value.NumEPriceLevels()),
		SalesTariffEntry: listOf(
			value.SalesTariffEntry(),
			encodeSalesTariffEntryType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readSampledValueType reads the fields of a SampledValueType.
func readSampledValueType(obj *object) types.SampledValueTypeFields {
	return types.SampledValueTypeFields{
		Value: required(obj, "value", decimal),
		Context: optional(
			obj,
			"context",
			fromText(
				"ReadingContextEnumType",
				types.ParseReadingContextEnumType,
			),
		),
		Measurand: optional(
			obj,
			"measurand",
			fromText("MeasurandEnumType", types.ParseMeasurandEnumType),
		),
		Phase: optional(
			obj,
			"phase",
			fromText("PhaseEnumType", types.ParsePhaseEnumType),
		),
		Location: optional(
			obj,
			"location",
			fromText("LocationEnumType", types.ParseLocationEnumType),
		),
		SignedMeterValue: optional(
			obj,
			"signedMeterValue",
			class(
				"SignedMeterValueType",
				"Datatypes 2.46",
				readSignedMeterValueType,
				alwaysValid(types.NewSignedMeterValueType),
			),
		),
		UnitOfMeasure: optional(
			obj,
			"unitOfMeasure",
			class(
				"UnitOfMeasureType",
				"Datatypes 2.49",
				readUnitOfMeasureType,
				alwaysValid(types.NewUnitOfMeasureType),
			),
		),
		CustomData: optional(obj, "customData", customData),
	}
}

// sampledValueTypeJSON is the JSON form of SampledValueType (Datatypes 2.41).
type sampledValueTypeJSON struct {
	Value            json.Number               `json:"value"`
	Context          *string                   `json:"context,omitempty"`
	Measurand        *string                   `json:"measurand,omitempty"`
	Phase            *string                   `json:"phase,omitempty"`
	Location         *string                   `json:"location,omitempty"`
	SignedMeterValue *signedMeterValueTypeJSON `json:"signedMeterValue,omitempty"`
	UnitOfMeasure    *unitOfMeasureTypeJSON    `json:"unitOfMeasure,omitempty"`
	CustomData       customDataJSON            `json:"customData,omitempty"`
}

// encodeSampledValueType returns the JSON form of value.
func encodeSampledValueType(value types.SampledValueType) sampledValueTypeJSON {
	return sampledValueTypeJSON{
		Value:     decimalNumber(value.Value()),
		Context:   optionalEnum(value.Context()),
		Measurand: optionalEnum(value.Measurand()),
		Phase:     optionalEnum(value.Phase()),
		Location:  optionalEnum(value.Location()),
		SignedMeterValue: optionalClass(
			value.SignedMeterValue(),
			encodeSignedMeterValueType,
		),
		UnitOfMeasure: optionalClass(
			value.UnitOfMeasure(),
			encodeUnitOfMeasureType,
		),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// readSignedMeterValueType reads the fields of a SignedMeterValueType.
func readSignedMeterValueType(obj *object) types.SignedMeterValueTypeFields {
	return types.SignedMeterValueTypeFields{
		SignedMeterData: required(obj, "signedMeterData", string2500()),
		SigningMethod:   required(obj, "signingMethod", string50()),
		EncodingMethod:  required(obj, "encodingMethod", string50()),
		PublicKey:       required(obj, "publicKey", string2500()),
		CustomData:      optional(obj, "customData", customData),
	}
}

// signedMeterValueTypeJSON is the JSON form of SignedMeterValueType (Datatypes
// 2.46).
type signedMeterValueTypeJSON struct {
	SignedMeterData string         `json:"signedMeterData"`
	SigningMethod   string         `json:"signingMethod"`
	EncodingMethod  string         `json:"encodingMethod"`
	PublicKey       string         `json:"publicKey"`
	CustomData      customDataJSON `json:"customData,omitempty"`
}

// encodeSignedMeterValueType returns the JSON form of value.
func encodeSignedMeterValueType(
	value types.SignedMeterValueType,
) signedMeterValueTypeJSON {
	return signedMeterValueTypeJSON{
		SignedMeterData: text(value.SignedMeterData()),
		SigningMethod:   text(value.SigningMethod()),
		EncodingMethod:  text(value.EncodingMethod()),
		PublicKey:       text(value.PublicKey()),
		CustomData:      optionalCustomData(value.CustomData()),
	}
}

// readTransactionType reads the fields of a TransactionType.
func readTransactionType(obj *object) types.TransactionTypeFields {
	return types.TransactionTypeFields{
		TransactionId: required(obj, "transactionId", identifierString36()),
		ChargingState: optional(
			obj,
			"chargingState",
			fromText("ChargingStateEnumType", types.ParseChargingStateEnumType),
		),
		TimeSpentCharging: optional(obj, "timeSpentCharging", integer),
		StoppedReason: optional(
			obj,
			"stoppedReason",
			fromText("ReasonEnumType", types.ParseReasonEnumType),
		),
		RemoteStartId: optional(obj, "remoteStartId", integer),
		CustomData:    optional(obj, "customData", customData),
	}
}

// transactionTypeJSON is the JSON form of TransactionType (Datatypes 2.48).
type transactionTypeJSON struct {
	TransactionId     string         `json:"transactionId"`
	ChargingState     *string        `json:"chargingState,omitempty"`
	TimeSpentCharging *int32         `json:"timeSpentCharging,omitempty"`
	StoppedReason     *string        `json:"stoppedReason,omitempty"`
	RemoteStartId     *int32         `json:"remoteStartId,omitempty"`
	CustomData        customDataJSON `json:"customData,omitempty"`
}

// encodeTransactionType returns the JSON form of value.
func encodeTransactionType(value types.TransactionType) transactionTypeJSON {
	return transactionTypeJSON{
		TransactionId:     text(value.TransactionId()),
		ChargingState:     optionalEnum(value.ChargingState()),
		TimeSpentCharging: optionalInteger(value.TimeSpentCharging()),
		StoppedReason:     optionalEnum(value.StoppedReason()),
		RemoteStartId:     optionalInteger(value.RemoteStartId()),
		CustomData:        optionalCustomData(value.CustomData()),
	}
}

// readUnitOfMeasureType reads the fields of a UnitOfMeasureType.
func readUnitOfMeasureType(obj *object) types.UnitOfMeasureTypeFields {
	return types.UnitOfMeasureTypeFields{
		Unit:       optional(obj, "unit", string20()),
		Multiplier: optional(obj, "multiplier", integer),
		CustomData: optional(obj, "customData", customData),
	}
}

// unitOfMeasureTypeJSON is the JSON form of UnitOfMeasureType (Datatypes 2.49).
type unitOfMeasureTypeJSON struct {
	Unit       *string        `json:"unit,omitempty"`
	Multiplier *int32         `json:"multiplier,omitempty"`
	CustomData customDataJSON `json:"customData,omitempty"`
}

// encodeUnitOfMeasureType returns the JSON form of value.
func encodeUnitOfMeasureType(
	value types.UnitOfMeasureType,
) unitOfMeasureTypeJSON {
	return unitOfMeasureTypeJSON{
		Unit:       optionalText(value.Unit()),
		Multiplier: optionalInteger(value.Multiplier()),
		CustomData: optionalCustomData(value.CustomData()),
	}
}

// string32 reads a field of type string[0..32].
func string32() valueParser[types.String32] {
	return fromText("string[0..32]", types.NewString32)
}
