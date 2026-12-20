//go:build !unit && !integration

package ocpp201j_test

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

// The schema conformance tests check every codec against the JSON schema
// of its message (Part 3). The schemas in testdata/schemas are the 128
// draft-06 files of OCPP 2.0.1, copied from
// spec.d/2.0.1/OCPP-2.0.1_part3_JSON_schemas of github.com/aasanchez/ocpp.md.
//
// Each test starts from the payload with every field in testdata/payloads,
// walks the schema of the message, and changes one field at a time. It then
// checks the PayloadError at that field: a missing required field, a field
// that the schema does not list (additionalProperties is false, section 9),
// an optional field that is null, {} or [] (section 4.1.5), a wrong JSON
// type, a string longer than maxLength, a value outside the enum, a text
// that is not a date-time, an integer with a fraction or outside minimum
// and maximum, and a list with more items than maxItems.

const (
	// schemaDir holds the official schemas.
	schemaDir = "testdata/schemas"
	// schemaExtension ends the file name of a schema.
	schemaExtension = ".json"
	// schemaCount is the number of schemas: a request and a response for
	// each of the 64 messages.
	schemaCount = 128
	// unknownField is a field that no schema lists.
	unknownField = "unknownField"
	// notInEnum is a text that no enum of the schemas holds.
	notInEnum = "NotAValue"
	// notDateTime is a text that is not a date-time.
	notDateTime = "not a date-time"
	// schemaText is the character of a long string.
	schemaText = "x"
	// schemaFraction is a number with a fraction.
	schemaFraction = 1.5
	// JSON types of the schemas.
	jsonObject  = "object"
	jsonArray   = "array"
	jsonString  = "string"
	jsonInteger = "integer"
	jsonNumber  = "number"
	jsonBoolean = "boolean"
	// formatDateTime is the format of a date-time string.
	formatDateTime = "date-time"
	// definitionsRef starts the reference to a definition.
	definitionsRef = "#/definitions/"
	// customDataType is the one class that allows other properties.
	customDataType = "CustomDataType"
	// firstItem is the index of the first item of a list.
	firstItem = 0
	// errFmtFault reports a missing fault.
	errFmtFault = "%s: expected %s at %q, got %v"
)

// schema is the part of a draft-06 JSON schema that the OCPP 2.0.1
// schemas use.
type schema struct {
	Type        string             `json:"type"`
	Ref         string             `json:"$ref"`
	Properties  map[string]*schema `json:"properties"`
	Required    []string           `json:"required"`
	Enum        []string           `json:"enum"`
	MaxLength   *int               `json:"maxLength"`
	Format      string             `json:"format"`
	Items       *schema            `json:"items"`
	MaxItems    *int               `json:"maxItems"`
	Minimum     *json.Number       `json:"minimum"`
	Maximum     *json.Number       `json:"maximum"`
	Definitions map[string]*schema `json:"definitions"`
}

// fieldKind tells how a field occurs: required, optional, or as an item of
// a list.
type fieldKind int

const (
	// requiredField has cardinality 1..1.
	requiredField fieldKind = iota
	// optionalField has cardinality 0..1, or is a list with 0..n.
	optionalField
	// listItem is the first item of a list.
	listItem
)

// narrowerEnums lists the enum values that a rule of Part 2 forbids, by
// the schema name, the field path and the value. The schemas allow them.
func narrowerEnums() map[string]string {
	return map[string]string{
		// Messages 1.44.1: "ChargingProfilePurpose MUST be set to
		// TxProfile".
		"RequestStartTransactionRequest/" +
			"chargingProfile.chargingProfilePurpose": "TxProfile",
		// Enumerations 3.61: "SOAP is currently not a valid value for
		// OCPP 2.0."
		"SetNetworkProfileRequest/connectionData.ocppTransport": "JSON",
	}
}

// schemaCodec decodes a payload as one message and encodes it again.
type schemaCodec func(payload json.RawMessage) (json.RawMessage, error)

// requestCodec is the schemaCodec of the request P.
func requestCodec[P ocpp201j.RequestPayload](
	payload json.RawMessage,
) (json.RawMessage, error) {
	message, err := ocpp201j.DecodeRequest[P](payload)
	if err != nil {
		return nil, err
	}

	//nolint:wrapcheck // The tests inspect the error of EncodeRequest.
	return ocpp201j.EncodeRequest(message)
}

// responseCodec is the schemaCodec of the response P.
func responseCodec[P ocpp201j.ResponsePayload](
	payload json.RawMessage,
) (json.RawMessage, error) {
	message, err := ocpp201j.DecodeResponse[P](payload)
	if err != nil {
		return nil, err
	}

	//nolint:wrapcheck // The tests inspect the error of EncodeResponse.
	return ocpp201j.EncodeResponse(message)
}

// conformance holds what the checks of one message need.
type conformance struct {
	name        string
	codec       schemaCodec
	definitions map[string]*schema
	base        any
}

// step is one element of a path: a field name, or the index of a list
// item when name is empty.
type step struct {
	name  string
	index int
}

// codecTable maps the name of each schema, without .json, to the codec of
// its message.
type codecTable map[string]schemaCodec

// addCodec adds codec, the codec of the schema name, to codecs.
func addCodec(codecs codecTable, name string, codec schemaCodec) {
	codecs[name] = codec
}

// fieldPath is the path of a field, as steps and in the spelling of
// PayloadError.Field.
type fieldPath struct {
	steps []step
	text  string
}

// child returns the path of the field name inside path.
func (path fieldPath) child(name string) fieldPath {
	text := name
	if path.text != "" {
		text = path.text + "." + name
	}

	next := step{name: name, index: firstItem}

	return fieldPath{steps: append(slices.Clone(path.steps), next), text: text}
}

// item returns the path of the first item of the list at path.
func (path fieldPath) item() fieldPath {
	next := step{name: "", index: firstItem}

	return fieldPath{
		steps: append(slices.Clone(path.steps), next),
		text:  path.text + "[" + strconv.Itoa(firstItem) + "]",
	}
}

func TestSchemaConformance_everySchemaHasACodec(t *testing.T) {
	t.Parallel()

	names := schemaNames(t)
	codecs := schemaCodecs()

	if len(names) != schemaCount || len(codecs) != schemaCount {
		t.Fatalf(
			"got %d schemas and %d codecs, want %d",
			len(names), len(codecs), schemaCount,
		)
	}

	for _, name := range names {
		if codecs[name] == nil {
			t.Errorf("no codec for the schema %s", name)
		}
	}
}

func TestSchemaConformance(t *testing.T) {
	t.Parallel()

	codecs := schemaCodecs()

	for _, name := range schemaNames(t) {
		root := loadSchema(t, name)
		check := conformance{
			name:        name,
			codec:       codecs[name],
			definitions: root.Definitions,
			base:        decodeJSON(t, readPayloadFile(t, name).Full),
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			check.object(t, root, fieldPath{steps: nil, text: ""})
		})
	}
}

// schemaNames returns the names of the schemas, without .json.
func schemaNames(t *testing.T) []string {
	t.Helper()

	entries, err := fs.ReadDir(os.DirFS(schemaDir), ".")
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	names := make([]string, len(entries))
	for index, entry := range entries {
		names[index] = strings.TrimSuffix(entry.Name(), schemaExtension)
	}

	return names
}

// loadSchema reads the schema name.
func loadSchema(t *testing.T, name string) *schema {
	t.Helper()

	data, err := fs.ReadFile(os.DirFS(schemaDir), name+schemaExtension)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	var root schema

	err = json.Unmarshal(data, &root)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return &root
}

// resolve returns the definition that rules refers to, or rules.
func (check conformance) resolve(rules *schema) *schema {
	if rules.Ref == "" {
		return rules
	}

	return check.definitions[strings.TrimPrefix(rules.Ref, definitionsRef)]
}

// object checks the object at path and each of its fields.
func (check conformance) object(
	t *testing.T,
	rules *schema,
	path fieldPath,
) {
	t.Helper()

	check.expectFault(
		t, withExtra(check.base, path), path.child(unknownField).text,
		ocpp201j.ErrorCodeProtocolError,
	)

	for _, name := range slices.Sorted(mapsKeys(rules.Properties)) {
		kind := optionalField
		if slices.Contains(rules.Required, name) {
			kind = requiredField
		}

		check.field(t, rules.Properties[name], path.child(name), kind)
	}
}

// customData checks that a customData object accepts other properties.
func (check conformance) customData(t *testing.T, path fieldPath) {
	t.Helper()

	check.expectAccepted(t, withExtra(check.base, path), path)
	check.expectFault(
		t, without(check.base, path.child("vendorId")),
		path.child("vendorId").text,
		ocpp201j.ErrorCodeOccurrenceConstraintViolation,
	)
}

// field checks the rules that the schema states for one field.
func (check conformance) field(
	t *testing.T,
	reference *schema,
	path fieldPath,
	kind fieldKind,
) {
	t.Helper()

	rules := check.resolve(reference)
	check.occurrence(t, path, kind)

	// A field of type anyType, such as data, has no type in the schema.
	if rules.Type != "" {
		check.expectFault(
			t, withValue(check.base, path, wrongType(rules.Type)),
			path.text, ocpp201j.ErrorCodeTypeConstraintViolation,
		)
	}

	switch rules.Type {
	case jsonObject:
		if reference.Ref == definitionsRef+customDataType {
			check.customData(t, path)

			return
		}

		check.object(t, rules, path)
	case jsonArray:
		check.list(t, rules, path, kind)
	case jsonString:
		check.text(t, rules, path)
	case jsonInteger:
		check.integer(t, rules, path)
	default:
		// A number or a boolean has no other rule in the schemas.
	}
}

// occurrence checks that a required field cannot be missing, and that an
// optional field cannot be null, {} or [] (section 4.1.5).
func (check conformance) occurrence(
	t *testing.T,
	path fieldPath,
	kind fieldKind,
) {
	t.Helper()

	switch kind {
	case requiredField:
		check.expectFault(
			t, without(check.base, path), path.text,
			ocpp201j.ErrorCodeOccurrenceConstraintViolation,
		)
	case optionalField:
		for _, empty := range []any{nil, map[string]any{}, []any{}} {
			check.expectFault(
				t, withValue(check.base, path, empty), path.text,
				ocpp201j.ErrorCodeTypeConstraintViolation,
			)
		}
	case listItem:
		// An item of a list is neither missing nor empty.
	default:
		t.Fatalf("unknown field kind %d", kind)
	}
}

// list checks the cardinality of the list at path and its first item.
func (check conformance) list(
	t *testing.T,
	rules *schema,
	path fieldPath,
	kind fieldKind,
) {
	t.Helper()

	if kind == requiredField {
		check.expectFault(
			t, withValue(check.base, path, []any{}), path.text,
			ocpp201j.ErrorCodeOccurrenceConstraintViolation,
		)
	}

	if rules.MaxItems != nil {
		item := valueAt(check.base, path.item())
		items := slices.Repeat([]any{item}, *rules.MaxItems+fnOneMore)

		check.expectFault(
			t, withValue(check.base, path, items), path.text,
			ocpp201j.ErrorCodeOccurrenceConstraintViolation,
		)
	}

	check.field(t, rules.Items, path.item(), listItem)
}

// text checks the enum, maxLength and format of a string field.
func (check conformance) text(t *testing.T, rules *schema, path fieldPath) {
	t.Helper()

	only, narrower := narrowerEnums()[check.name+"/"+path.text]

	for _, value := range rules.Enum {
		if narrower && value != only {
			check.expectFault(
				t, withValue(check.base, path, value), path.text,
				ocpp201j.ErrorCodePropertyConstraintViolation,
			)

			continue
		}

		check.expectAccepted(t, withValue(check.base, path, value), path)
	}

	if rules.Enum != nil {
		check.expectFault(
			t, withValue(check.base, path, notInEnum), path.text,
			ocpp201j.ErrorCodePropertyConstraintViolation,
		)
	}

	if rules.MaxLength != nil {
		longest := strings.Repeat(schemaText, *rules.MaxLength)
		check.expectAccepted(t, withValue(check.base, path, longest), path)
		check.expectFault(
			t, withValue(check.base, path, longest+schemaText), path.text,
			ocpp201j.ErrorCodePropertyConstraintViolation,
		)
	}

	if rules.Format == formatDateTime {
		check.expectFault(
			t, withValue(check.base, path, notDateTime), path.text,
			ocpp201j.ErrorCodePropertyConstraintViolation,
		)
	}
}

// integer checks the fraction, minimum and maximum of an integer field.
func (check conformance) integer(
	t *testing.T,
	rules *schema,
	path fieldPath,
) {
	t.Helper()

	check.expectFault(
		t, withValue(check.base, path, schemaFraction), path.text,
		ocpp201j.ErrorCodeTypeConstraintViolation,
	)

	if rules.Minimum != nil {
		minimum := mustInt(t, *rules.Minimum)
		check.expectAccepted(t, withValue(check.base, path, minimum), path)
		check.expectFault(
			t, withValue(check.base, path, minimum-fnOneMore), path.text,
			ocpp201j.ErrorCodePropertyConstraintViolation,
		)
	}

	if rules.Maximum != nil {
		maximum := mustInt(t, *rules.Maximum)
		check.expectAccepted(t, withValue(check.base, path, maximum), path)
		check.expectFault(
			t, withValue(check.base, path, maximum+fnOneMore), path.text,
			ocpp201j.ErrorCodePropertyConstraintViolation,
		)
	}
}

// expectAccepted checks that payload has no fault at path. A rule that
// links two fields can still report the other field.
func (check conformance) expectAccepted(
	t *testing.T,
	payload any,
	path fieldPath,
) {
	t.Helper()

	data := marshalJSON(t, payload)

	_, err := check.codec(data)
	if err == nil {
		return
	}

	for _, fault := range fnPayloadErrors(t, err) {
		if fault.Field == path.text {
			t.Errorf("%s: unexpected fault %v", data, fault)
		}
	}
}

// expectFault checks that payload has a fault at field with code.
func (check conformance) expectFault(
	t *testing.T,
	payload any,
	field string,
	code ocpp201j.ErrorCode,
) {
	t.Helper()

	data := marshalJSON(t, payload)

	_, err := check.codec(data)
	if err == nil {
		t.Errorf(errFmtFault, data, code, field, nil)

		return
	}

	faults := fnPayloadErrors(t, err)
	if !slices.ContainsFunc(faults, func(fault *ocpp201j.PayloadError) bool {
		return fault.Field == field && fault.ErrorCode == code
	}) {
		t.Errorf(errFmtFault, data, code, field, err)
	}
}

// wrongType returns a JSON value whose type is not jsonType.
func wrongType(jsonType string) any {
	if jsonType == jsonString {
		return true
	}

	return schemaText
}

// mustInt returns number, such as 0.0, as an integer, or fails the test.
func mustInt(t *testing.T, number json.Number) int64 {
	t.Helper()

	value, err := number.Float64()
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return int64(value)
}

// mapsKeys returns the keys of properties.
func mapsKeys(properties map[string]*schema) func(func(string) bool) {
	return func(yield func(string) bool) {
		for name := range properties {
			if !yield(name) {
				return
			}
		}
	}
}

// decodeJSON returns data as a JSON value, with numbers as json.Number.
func decodeJSON(t *testing.T, data json.RawMessage) any {
	t.Helper()

	var value any

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	err := decoder.Decode(&value)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return value
}

// marshalJSON returns value as JSON, or fails the test.
func marshalJSON(t *testing.T, value any) json.RawMessage {
	t.Helper()

	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return data
}

// deepCopy returns a copy of the JSON value value.
func deepCopy(value any) any {
	switch value := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(value))
		for name, item := range value {
			result[name] = deepCopy(item)
		}

		return result
	case []any:
		result := make([]any, len(value))
		for index, item := range value {
			result[index] = deepCopy(item)
		}

		return result
	default:
		return value
	}
}

// valueAt returns the value at path in payload.
func valueAt(payload any, path fieldPath) any {
	value := payload
	for _, next := range path.steps {
		value = childOf(value, next)
	}

	return value
}

// childOf returns the field or the item of value that next names.
func childOf(value any, next step) any {
	if list, isList := value.([]any); isList {
		return list[next.index]
	}

	if object, isObject := value.(map[string]any); isObject {
		return object[next.name]
	}

	return nil
}

// edit returns a copy of payload with change applied to the parent of the
// value at path and the last step of path.
func edit(
	payload any,
	path fieldPath,
	change func(parent any, last step),
) any {
	result := deepCopy(payload)
	last := len(path.steps) - fnOneMore
	parent := valueAt(result, fieldPath{steps: path.steps[:last], text: ""})
	change(parent, path.steps[last])

	return result
}

// withValue returns a copy of payload where the field at path is value.
func withValue(payload any, path fieldPath, value any) any {
	return edit(payload, path, func(parent any, last step) {
		if list, isList := parent.([]any); isList {
			list[last.index] = value
		}

		if object, isObject := parent.(map[string]any); isObject {
			object[last.name] = value
		}
	})
}

// without returns a copy of payload without the field at path.
func without(payload any, path fieldPath) any {
	return edit(payload, path, func(parent any, last step) {
		if object, isObject := parent.(map[string]any); isObject {
			delete(object, last.name)
		}
	})
}

// withExtra returns a copy of payload where the object at path has the
// extra field unknownField.
func withExtra(payload any, path fieldPath) any {
	return withValue(payload, path.child(unknownField), schemaText)
}
