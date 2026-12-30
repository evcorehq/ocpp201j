package ocpp201j

import (
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"slices"
	"unicode/utf8"

	types "github.com/evcorehq/ocpp201types"
)

// Names of the fields whose value the application gives as JSON text.
const (
	dataField       = "data"
	customDataField = "customData"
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

// optionalForm returns the JSON form of value, or nil if value is nil or has no
// field: "{}" is not allowed for an optional field (section 4.1.5). It is for
// the classes in which every field is optional.
func optionalForm[T, J any](value *T, encode func(T) J) *J {
	form := optionalClass(value, encode)
	if form == nil || reflect.ValueOf(*form).IsZero() {
		return nil
	}

	return form
}

// anyJSON is the JSON form of a field of type anyType: its JSON text.
type anyJSON json.RawMessage

// MarshalJSON implements [json.Marshaler]. It refuses a value that is not JSON
// encoded with UTF-8.
func (value anyJSON) MarshalJSON() ([]byte, error) {
	if !isJSON(value) {
		return nil, notJSON(dataField, string(value))
	}

	return value, nil
}

// optionalAnyJSON returns the JSON form of value, or nil for a value that is
// left out: null, {} or [] (section 4.1.5).
func optionalAnyJSON(value json.RawMessage) anyJSON {
	if isEmptyValue(value) {
		return nil
	}

	return anyJSON(value)
}

// customDataJSON is the JSON form of a CustomDataType: vendorId, a string,
// and the other properties, each as its JSON text, by name (section 9).
type customDataJSON map[string]any

// MarshalJSON implements [json.Marshaler]. It refuses a name and a value that
// are not JSON encoded with UTF-8: encoding/json would write a wrong name with
// U+FFFD, so two names could become one.
func (form customDataJSON) MarshalJSON() ([]byte, error) {
	for _, name := range slices.Sorted(maps.Keys(form)) {
		if !utf8.ValidString(name) {
			return nil, notJSON(customDataField, name)
		}

		property, isText := form[name].(json.RawMessage)
		if isText && !isJSON(property) {
			return nil, notJSON(
				joinPath(customDataField, name), string(property),
			)
		}
	}

	return marshalPayload(map[string]any(form))
}

// notJSON returns the fault of a value of field that is not JSON encoded with
// UTF-8 (section 4.1.2).
func notJSON(field, value string) *PayloadError {
	return &PayloadError{
		Field:     field,
		Value:     value,
		ErrorCode: ErrorCodeFormatViolation,
		Rule:      jsonRule,
		Section:   specName + section412,
		Err:       ErrInvalidMessage,
	}
}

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
// message. It fails only when data or a customData is not JSON encoded with
// UTF-8: a FormatViolation.
func marshalPayload(value any) (json.RawMessage, error) {
	data, err := json.Marshal(value)
	if fault, isFault := errors.AsType[*PayloadError](err); isFault {
		return nil, errors.Join(fault)
	}

	if err != nil {
		return nil, errors.Join(notJSON("", ""))
	}

	return data, nil
}

// checkBuild returns the error of the constructor of ocpp201messages that
// rebuilds a message from its own fields, as a *PayloadError for each rule.
func checkBuild(section string, err error) error {
	if err == nil {
		return nil
	}

	dec := newDecoder()
	dec.buildFaults("", partTwo+section, err)

	return dec.err()
}
