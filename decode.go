package ocpp201j

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	types "github.com/evcorehq/ocpp201types"
)

// References and rules that [PayloadError] cites for the faults that this
// package finds itself.
const (
	// partTwo is the prefix of a section of OCPP 2.0.1 Part 2, such as
	// "Messages 1.2.1" or "Datatypes 2.28".
	partTwo = "OCPP 2.0.1 Part 2 "
	// section9 is the section of the customData extension.
	section9 = "9"
	// extraFieldRule is the rule of section 9 against extra fields.
	extraFieldRule = "In the JSON schema files all classes have the " +
		"attribute additionalProperties set to false, such that a JSON " +
		"parser will not accept any other properties in the message."
	// emptyFieldRule is the rule of section 4.1.5 for an optional field.
	emptyFieldRule = "OCPP only allows 1 option: Do no put the field in " +
		"the payload (so null, {} or [] are not allowed for an empty " +
		"field)."
	// requiredRule is the first word of the description of a field with
	// cardinality 1..1 or 1..* in the tables of Part 2.
	requiredRule = "Required"
	// vendorIdRule is the rule of section 9 for the vendorId of customData.
	vendorIdRule = "\"CustomDataType\", which has only one required " +
		"property: \"vendorId\", which is used to identify the kind of " +
		"customization."
	// vendorIdField is the name of the required field of customData.
	vendorIdField = "vendorId"
)

// Field types of OCPP 2.0.1, as the tables of Part 2 write them. A field
// with the wrong JSON type cites its field type as the rule.
const (
	typeInteger    = "integer"
	typeDateTime   = "dateTime"
	typeString255  = "string[0..255]"
	typeCustomData = "CustomDataType"
)

// integerBits makes strconv.ParseInt return a number in the range of
// [types.Integer], a signed 32-bit integer, on every platform.
const integerBits = 32

// integerRule is the Rule of ocpp201types for a value out of the range of
// [types.Integer] (Part 2, Generic, section 2.1.4, Table 1). On a 32-bit
// platform every int fits in that range, so types.NewInteger cannot reject
// a number that strconv.ParseInt cuts. The decoder then reports the fault
// itself, with the same Rule.
const (
	integerRule    = "32 bit (31 bit resolution, 1 sign bit)"
	integerSection = "Generic 2.1.4"
)

// Bytes that start a JSON value.
const (
	quote      = '"'
	arrayStart = '['
)

// The JSON literals of a boolean and the empty values of section 4.1.5.
const (
	jsonEmptyObject = "{}"
	jsonEmptyArray  = "[]"
)

// noFaults is the count of a decoder with no faults.
const noFaults = 0

// Limits of a list. noMaximum is the maximum of a list with cardinality
// 0..* or 1..*, and minItems the least number of items of a list that is
// present (the JSON schemas of Part 3 set minItems to 1).
const (
	noMaximum = 0
	minItems  = 1
)

// cardinalitySeparator separates the minimum and the maximum of a
// cardinality, such as "0..4".
const cardinalitySeparator = ".."

// maxFaults is the largest number of faults that an error for one Payload
// joins. A Payload of 1 MiB can hold 300,000 empty items, and an error for each
// of them would take hundreds of MiB.
const maxFaults = 100

// decoder collects the faults of one Payload, up to maxFaults.
type decoder struct {
	errs []error
	// faults is the number of all faults, also of those that errs leaves
	// out.
	faults int
}

// newDecoder returns a decoder without a fault.
func newDecoder() *decoder {
	return &decoder{errs: nil, faults: noFaults}
}

// add records a fault.
func (d *decoder) add(err *PayloadError) {
	d.faults++

	if len(d.errs) < maxFaults {
		d.errs = append(d.errs, err)
	}
}

// count returns the number of faults so far.
func (d *decoder) count() int {
	return d.faults
}

// isFull tells that the error has room for no other fault, so the rest of a
// list does not need to be read.
func (d *decoder) isFull() bool {
	return d.faults >= maxFaults
}

// err returns the faults joined, or nil.
func (d *decoder) err() error {
	return errors.Join(d.errs...)
}

// fault records a fault that this package found.
func (d *decoder) fault(
	code ErrorCode,
	field, value, rule, section string,
) {
	d.add(&PayloadError{
		Field:     field,
		Value:     value,
		ErrorCode: code,
		Rule:      rule,
		Section:   section,
		Err:       ErrInvalidMessage,
	})
}

// typeFault records a field with the wrong JSON type.
func (d *decoder) typeFault(field, value, fieldType, section string) {
	d.fault(
		ErrorCodeTypeConstraintViolation, field, value, fieldType, section,
	)
}

// valueFaults records each *ocpp201types.ValidationError in err as a
// PropertyConstraintViolation of the field at path. value is the JSON
// value as received.
func (d *decoder) valueFaults(path, value, section string, err error) {
	d.typesFaults(path, value, section, err, propertyFault)
}

// buildFaults records the errors of a constructor of a class or a message.
// The decoder checks every required field and every cardinality itself, so
// such a constructor returns ErrEmptyValue only for a rule of a message
// that needs a value, an OccurrenceConstraintViolation; any other error is
// a PropertyConstraintViolation.
func (d *decoder) buildFaults(path, section string, err error) {
	d.typesFaults(path, "", section, err, buildFault)
}

// propertyFault returns the ErrorCode of a value that a value constructor
// of ocpp201types rejects.
func propertyFault(error) ErrorCode {
	return ErrorCodePropertyConstraintViolation
}

// buildFault returns the ErrorCode of an error of a constructor of a class
// or a message.
func buildFault(cause error) ErrorCode {
	if errors.Is(cause, types.ErrEmptyValue) {
		return ErrorCodeOccurrenceConstraintViolation
	}

	return ErrorCodePropertyConstraintViolation
}

// typesFaults records each *ocpp201types.ValidationError in err, with the
// ErrorCode that codeOf returns for it. section is the section of the
// object, for an error with no section of its own.
func (d *decoder) typesFaults(
	path, value, section string,
	err error,
	codeOf func(error) ErrorCode,
) {
	for _, cause := range types.ValidationErrors(err) {
		causeSection := section
		if cause.Section != "" {
			causeSection = partTwo + cause.Section
		}

		causeValue := value
		if causeValue == "" {
			causeValue = cause.Value
		}

		d.add(&PayloadError{
			Field:     joinPath(path, cause.Field),
			Value:     causeValue,
			ErrorCode: codeOf(cause),
			Rule:      cause.Rule,
			Section:   causeSection,
			Err:       cause,
		})
	}
}

// joinPath returns the path of field inside the object at path.
func joinPath(path, field string) string {
	switch {
	case field == "":
		return path
	case path == "":
		return field
	case field[firstByte] == arrayStart:
		return path + field
	default:
		return path + "." + field
	}
}

// indexPath returns the path of item index of the list at path.
func indexPath(path string, index int) string {
	return path + "[" + strconv.Itoa(index) + "]"
}

// object reads the fields of one JSON object of a Payload.
type object struct {
	dec     *decoder
	path    string
	section string
	fields  map[string]json.RawMessage
}

// openPayload reads payload as the Payload of a message whose fields
// section of Part 2 states. It returns the object of the Payload, or false
// after it records a FormatViolation if payload is not valid JSON encoded
// with UTF-8, or is not a JSON object and not null. A null Payload has no
// fields (section 4.1.5).
func openPayload(
	dec *decoder,
	payload json.RawMessage,
	section string,
) (*object, bool) {
	if checkJSON(fieldPayload, payload) != nil {
		dec.fault(
			ErrorCodeFormatViolation, "", string(payload),
			jsonRule, specName+section412,
		)

		return nil, false
	}

	fields := map[string]json.RawMessage{}

	unmarshalErr := json.Unmarshal(payload, &fields)
	if unmarshalErr != nil {
		dec.fault(
			ErrorCodeFormatViolation, "", string(payload),
			payloadRule, specName+section415,
		)

		return nil, false
	}

	return &object{
		dec:     dec,
		path:    "",
		section: partTwo + section,
		fields:  fields,
	}, true
}

// child reads raw, the value of the field at path, as a JSON object whose
// fields section states. It records a TypeConstraintViolation with the
// field type ocppType and returns false if raw is not a JSON object.
func (obj *object) child(
	path string,
	raw json.RawMessage,
	ocppType, section string,
) (*object, bool) {
	var fields map[string]json.RawMessage

	if raw[firstByte] != objectStart ||
		json.Unmarshal(raw, &fields) != nil {
		obj.dec.typeFault(path, string(raw), ocppType, obj.section)

		return nil, false
	}

	return &object{
		dec:     obj.dec,
		path:    path,
		section: section,
		fields:  fields,
	}, true
}

// take returns the value of the field name and removes it from the fields
// that are left. It returns false if the field is missing.
func (obj *object) take(name string) (json.RawMessage, bool) {
	raw, found := obj.fields[name]
	if found {
		delete(obj.fields, name)
	}

	return raw, found
}

// finish records a ProtocolError for each field that the schema of the
// object does not define (section 9), in the order of their names.
func (obj *object) finish() {
	for _, name := range slices.Sorted(maps.Keys(obj.fields)) {
		if obj.dec.isFull() {
			return
		}

		obj.dec.fault(
			ErrorCodeProtocolError,
			joinPath(obj.path, name),
			string(obj.fields[name]),
			extraFieldRule,
			specName+section9,
		)
	}
}

// valueParser reads raw, the JSON value of the field at path of the object
// obj, as a value of type T. It records the faults it finds and returns false
// if there is one.
type valueParser[T any] func(
	obj *object,
	path string,
	raw json.RawMessage,
) (T, bool)

// required returns the value of the field name of obj, read with parse. It
// records an OccurrenceConstraintViolation if the field is missing.
//
//nolint:ireturn // T is the type of the field.
func required[T any](obj *object, name string, parse valueParser[T]) T {
	raw, found := obj.take(name)
	if !found {
		obj.dec.fault(
			ErrorCodeOccurrenceConstraintViolation,
			joinPath(obj.path, name), "", requiredRule, obj.section,
		)

		var zero T

		return zero
	}

	value, _ := parse(obj, joinPath(obj.path, name), raw)

	return value
}

// optional returns the value of the field name of obj, read with parse, or
// nil if the field is missing or has a fault.
func optional[T any](obj *object, name string, parse valueParser[T]) *T {
	raw, found := obj.takeOptional(name)
	if !found {
		return nil
	}

	value, ok := parse(obj, joinPath(obj.path, name), raw)
	if !ok {
		return nil
	}

	return &value
}

// optionalList returns the list in the field name of obj, read with parse,
// or nil if the field is missing or has a fault. The Fields structs of
// ocpp201types and ocpp201messages hold an optional list as a nil slice
// when it is absent.
func optionalList[T any](
	obj *object,
	name string,
	parse valueParser[[]T],
) []T {
	raw, found := obj.takeOptional(name)
	if !found {
		return nil
	}

	values, _ := parse(obj, joinPath(obj.path, name), raw)

	return values
}

// takeOptional returns the value of the optional field name. It records a
// TypeConstraintViolation and returns false if the value is null, {} or []:
// section 4.1.5 allows only to leave an empty optional field out.
func (obj *object) takeOptional(name string) (json.RawMessage, bool) {
	raw, found := obj.take(name)
	if !found {
		return nil, false
	}

	if isEmptyValue(raw) {
		obj.dec.typeFault(
			joinPath(obj.path, name), string(raw),
			emptyFieldRule, specName+section415,
		)

		return nil, false
	}

	return raw, true
}

// isEmptyValue tells whether raw is null, {} or [], which section 4.1.5 does
// not allow for an optional field.
func isEmptyValue(raw json.RawMessage) bool {
	var compact bytes.Buffer

	compactErr := json.Compact(&compact, raw)
	if compactErr != nil {
		return false
	}

	switch compact.String() {
	case jsonNull, jsonEmptyObject, jsonEmptyArray:
		return true
	default:
		return false
	}
}

// jsonText returns the JSON string in raw. It records a
// TypeConstraintViolation with the field type ocppType if raw is not a
// JSON string.
func jsonText(
	obj *object,
	path string,
	raw json.RawMessage,
	ocppType string,
) (string, bool) {
	var value string

	if raw[firstByte] != quote || json.Unmarshal(raw, &value) != nil {
		obj.dec.typeFault(path, string(raw), ocppType, obj.section)

		return "", false
	}

	return value, true
}

// fromText returns a valueParser for a field whose JSON value is a string
// that build turns into a value of OCPP 2.0.1, such as a string[0..20], an
// identifierString, a dateTime or an enumeration. A string that build
// rejects is a PropertyConstraintViolation.
func fromText[T any](
	ocppType string,
	build func(string) (T, error),
) valueParser[T] {
	return func(obj *object, path string, raw json.RawMessage) (T, bool) {
		value, isText := jsonText(obj, path, raw, ocppType)
		if !isText {
			var zero T

			return zero, false
		}

		result, err := build(value)
		if err != nil {
			obj.dec.valueFaults(path, string(raw), obj.section, err)

			return result, false
		}

		return result, true
	}
}

// dateTime reads a field of type dateTime.
func dateTime() valueParser[types.DateTime] {
	return fromText(typeDateTime, types.NewDateTime)
}

// integer reads a field of type integer: a JSON number with a zero
// fractional part, such as 5, 5.0 or 5e0 (see integerText). A number with
// another fraction, such as 3.5, is a TypeConstraintViolation, and a number
// out of the range of [types.Integer] is a PropertyConstraintViolation.
func integer(
	obj *object,
	path string,
	raw json.RawMessage,
) (types.Integer, bool) {
	var number json.Number

	text, isInteger := "", false
	if isJSONNumber(raw) && json.Unmarshal(raw, &number) == nil {
		text, isInteger = integerText(number.String())
	}

	if !isInteger {
		obj.dec.typeFault(path, string(raw), typeInteger, obj.section)

		return types.Integer{}, false
	}

	whole, parseErr := strconv.ParseInt(text, decimalBase, integerBits)
	value, err := types.NewInteger(int(whole))

	if parseErr != nil {
		err = &types.ValidationError{
			Field:   "",
			Type:    typeInteger,
			Value:   string(raw),
			Rule:    integerRule,
			Section: integerSection,
			Err:     types.ErrInvalidValue,
		}
	}

	if err != nil {
		obj.dec.valueFaults(path, string(raw), obj.section, err)

		return types.Integer{}, false
	}

	return value, true
}

// isJSONNumber reports whether raw, a JSON value, starts as a number.
func isJSONNumber(raw json.RawMessage) bool {
	first := raw[firstByte]

	return first == '-' || (first >= '0' && first <= '9')
}

// optionalAny returns the value of the optional field name of obj, a
// field of type anyType: any JSON value, kept as its JSON text. It returns
// nil if the field is missing or empty (section 4.1.5).
func optionalAny(obj *object, name string) json.RawMessage {
	raw, found := obj.takeOptional(name)
	if !found {
		return nil
	}

	return bytes.Clone(raw)
}

// list returns a valueParser for a field that is a JSON array of values
// that item reads. ocppType is the field type of the items, and card the
// cardinality of the field, such as "1..*" or "0..4". A list that is
// present has at least one item: an empty optional list is left out
// (section 4.1.5), and a required one has a minimum of 1. The number after
// ".." is the maximum, unless it is "*".
func list[T any](
	ocppType, card string,
	item valueParser[T],
) valueParser[[]T] {
	maximum := maxItems(card)

	return func(obj *object, path string, raw json.RawMessage) ([]T, bool) {
		var items []json.RawMessage

		if raw[firstByte] != arrayStart ||
			json.Unmarshal(raw, &items) != nil {
			obj.dec.typeFault(path, string(raw), ocppType, obj.section)

			return nil, false
		}

		if !fitsCardinality(len(items), maximum) {
			obj.dec.fault(
				ErrorCodeOccurrenceConstraintViolation,
				path, string(raw), card, obj.section,
			)

			return nil, false
		}

		return listItems(obj, path, items, item)
	}
}

// listItems reads the items of the list at path of obj with item. It stops when
// the error has room for no other fault.
func listItems[T any](
	obj *object,
	path string,
	items []json.RawMessage,
	item valueParser[T],
) ([]T, bool) {
	before := obj.dec.count()
	// The values take much more memory than their JSON text, so a long list
	// of empty items gets no room before its items are read.
	values := make([]T, emptyLength, min(len(items), maxFaults))

	for index, raw := range items {
		if obj.dec.isFull() {
			return nil, false
		}

		value, _ := item(obj, indexPath(path, index), raw)
		values = append(values, value)
	}

	return values, obj.dec.count() == before
}

// maxItems returns the maximum of the cardinality card, such as 4 for
// "0..4", or noMaximum for "1..*".
func maxItems(card string) int {
	_, maxText, _ := strings.Cut(card, cardinalitySeparator)

	maximum, err := strconv.Atoi(maxText)
	if err != nil {
		return noMaximum
	}

	return maximum
}

// fitsCardinality reports whether a list that is present, with count
// items, fits a cardinality with the maximum maximum.
func fitsCardinality(count, maximum int) bool {
	return count >= minItems && (maximum == noMaximum || count <= maximum)
}

// class returns a valueParser for a field whose value is a class of
// ocpp201types: read reads its fields, and build is its constructor.
// ocppType is the name of the class, and section the section of Part 2
// that defines it. class calls build only when every field is correct.
func class[F, T any](
	ocppType, section string,
	read func(obj *object) F,
	build func(F) (T, error),
) valueParser[T] {
	return func(parent *object, path string, raw json.RawMessage) (T, bool) {
		var zero T

		obj, isObject := parent.child(
			path, raw, ocppType, partTwo+section,
		)
		if !isObject {
			return zero, false
		}

		before := obj.dec.count()
		fields := read(obj)
		obj.finish()

		if obj.dec.count() != before {
			return zero, false
		}

		value, err := build(fields)
		if err != nil {
			obj.dec.buildFaults(path, obj.section, err)

			return zero, false
		}

		return value, true
	}
}

// alwaysValid adapts a constructor of ocpp201types or ocpp201messages that
// returns no error to class and decodeInto.
func alwaysValid[F, T any](build func(F) T) func(F) (T, error) {
	return func(fields F) (T, error) {
		return build(fields), nil
	}
}

// customData reads a field of type CustomDataType: a JSON object with the
// required field vendorId, a string[0..255], and any other properties
// (section 9). It keeps each other property as its JSON text.
func customData(
	parent *object,
	path string,
	raw json.RawMessage,
) (types.CustomDataType, bool) {
	obj, isObject := parent.child(
		path, raw, typeCustomData, specName+section9,
	)
	if !isObject {
		return types.CustomDataType{}, false
	}

	before := obj.dec.count()

	vendorId, found := obj.take(vendorIdField)
	if !found {
		obj.dec.fault(
			ErrorCodeOccurrenceConstraintViolation,
			joinPath(path, vendorIdField), "", vendorIdRule, obj.section,
		)

		return types.CustomDataType{}, false
	}

	vendor, _ := fromText(typeString255, types.NewString255)(
		obj, joinPath(path, vendorIdField), vendorId,
	)
	if obj.dec.count() != before {
		return types.CustomDataType{}, false
	}

	var properties map[string]json.RawMessage
	if len(obj.fields) != noFaults {
		properties = obj.fields
	}

	return types.NewCustomDataType(types.CustomDataTypeFields{
		VendorId:   vendor,
		Properties: properties,
	}), true
}
