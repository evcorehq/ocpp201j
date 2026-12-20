package ocpp201j

import (
	"encoding/json"

	types "github.com/aasanchez/ocpp201types"
)

// textValue is a primitive string type of ocpp201types, such as String20 or
// IdentifierString36.
type textValue interface {
	Value() string
}

// optionalText returns the text of value, or nil if value is nil.
func optionalText[T textValue](value *T) *string {
	if value == nil {
		return nil
	}

	text := (*value).Value()

	return &text
}

// optionalEnum returns the text of value, or nil if value is nil.
func optionalEnum[E ~string](value *E) *string {
	if value == nil {
		return nil
	}

	text := string(*value)

	return &text
}

// optionalInteger returns the number of value, or nil if value is nil.
func optionalInteger(value *types.Integer) *int32 {
	if value == nil {
		return nil
	}

	number := value.Value()

	return &number
}

// optionalDateTime returns the text of value, or nil if value is nil.
func optionalDateTime(value *types.DateTime) *string {
	if value == nil {
		return nil
	}

	text := value.String()

	return &text
}

// optionalClass returns the JSON form of value, written with encode, or nil
// if value is nil.
func optionalClass[T, J any](value *T, encode func(T) J) *J {
	if value == nil {
		return nil
	}

	form := encode(*value)

	return &form
}

// listOf returns the JSON form of each item of values, written with encode.
// It returns nil for an empty list, so that an optional list that is
// absent is left out (section 4.1.5).
func listOf[T, J any](values []T, encode func(T) J) []J {
	if len(values) == emptyLength {
		return nil
	}

	forms := make([]J, len(values))
	for index, value := range values {
		forms[index] = encode(value)
	}

	return forms
}

// text returns the text of value.
func text[T textValue](value T) string {
	return value.Value()
}

// enum returns the text of value.
func enum[E ~string](value E) string {
	return string(value)
}

// integerNumber returns the number of value.
func integerNumber(value types.Integer) int32 {
	return value.Value()
}

// dateTimeText returns the text of value.
func dateTimeText(value types.DateTime) string {
	return value.String()
}

// customDataJSON is the JSON form of a CustomDataType: vendorId, a string,
// and the other properties, each as its JSON text, by name (section 9).
type customDataJSON map[string]any

// encodeCustomData returns the JSON form of value. The property vendorId
// holds the vendorId of value, also when the other properties have a
// property with that name.
func encodeCustomData(value types.CustomDataType) customDataJSON {
	form := customDataJSON{}
	for name, property := range value.Properties() {
		form[name] = property
	}

	form[vendorIdField] = value.VendorId().Value()

	return form
}

// optionalCustomData returns the JSON form of value, or nil if value is
// nil.
func optionalCustomData(value *types.CustomDataType) customDataJSON {
	if value == nil {
		return nil
	}

	return encodeCustomData(*value)
}

// marshalPayload returns the JSON text of value, the JSON form of a
// message. It fails only when a property of a customData is not valid
// JSON: a FormatViolation.
func marshalPayload(value any) (json.RawMessage, error) {
	data, err := json.Marshal(value)
	if err != nil {
		dec := &decoder{errs: nil}
		dec.fault(
			ErrorCodeFormatViolation, "", "", jsonRule, specName+section412,
		)

		return nil, dec.err()
	}

	return data, nil
}

// checkBuild returns the error of the constructor of ocpp201messages that
// rebuilds a message from its own fields, as a *PayloadError for each rule.
func checkBuild(section string, err error) error {
	if err == nil {
		return nil
	}

	dec := &decoder{errs: nil}
	dec.buildFaults("", partTwo+section, err)

	return dec.err()
}
