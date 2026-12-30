//go:build !functional && !integration

package ocpp201j_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/authorize"
	"github.com/evcorehq/ocpp201messages/bootnotification"
	"github.com/evcorehq/ocpp201messages/datatransfer"
	"github.com/evcorehq/ocpp201messages/heartbeat"
	"github.com/evcorehq/ocpp201messages/notifyevent"
	"github.com/evcorehq/ocpp201messages/sendlocallist"
	types "github.com/evcorehq/ocpp201types"
)

// Payloads, fields and sections that the generic tests use.
const (
	// bootResponse is a BootNotificationResponse.
	bootResponse = `{"currentTime":"2026-12-20T10:00:00Z",` +
		`"interval":300,"status":"Accepted"}`
	// authorizeResponse starts an AuthorizeResponse up to its
	// idTokenInfo.
	authorizeResponse = `{"idTokenInfo":`
	// idToken is an IdTokenType.
	//nolint:gosec // An OCPP IdTokenType, not a credential.
	idToken = `{"idToken":"A1","type":"Central"}`
	// fieldInterval, fieldCurrentTime and fieldStatus are fields of
	// BootNotificationResponse.
	fieldInterval    = "interval"
	fieldCurrentTime = "currentTime"
	fieldStatus      = "status"
	// ruleInteger is the field type integer.
	ruleInteger = "integer"
	// fieldVendorId is the vendorId of the customData of a request.
	fieldVendorId = "customData.vendorId"
	// vendorName is a vendorId of customData and DataTransfer.
	vendorName = "org.example"
	// errFmtGot reports an unexpected error.
	errFmtGot = "got %v"
	// twoFaults is the length of a list with two faults.
	twoFaults = 2
	// tooManyHashData is one item more than 0..4 allows.
	tooManyHashData = 5
	// Parts of JSON that the tests join.
	comma     = ","
	objectEnd = "}"
	// ruleRequired is the rule of a missing field.
	ruleRequired = "Required"
	// once replaces the first match only.
	once = 1
	// Sections of OCPP 2.0.1 that the faults cite.
	sectionBootResponse = "OCPP 2.0.1 Part 2 Messages 1.2.2"
	//nolint:gosec // The section of IdTokenInfoType, not a credential.
	sectionIdTokenInfo = "OCPP 2.0.1 Part 2 Datatypes 2.27"
	section9           = "OCPP 2.0.1 Part 4 section 9"
	partFour415        = "OCPP 2.0.1 Part 4 section 4.1.5"
	// tinyNumber is a number with a fraction that is not zero.
	tinyNumber = "1e-99999999999999999999"
	// tooLongVendorId is one character more than a vendorId allows.
	tooLongVendorId = 256
)

// bootResponseWith returns bootResponse with the interval text interval.
func bootResponseWith(interval string) string {
	return strings.Replace(bootResponse, "300", interval, once)
}

// heartbeatWith returns a HeartbeatRequest with customData customData.
func heartbeatWith(customData string) string {
	return `{"customData":` + customData + `}`
}

func TestDecodeRequest_nullIsEmpty(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.DecodeRequest[heartbeat.Request]([]byte(jsonNull))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}
}

func TestDecodeResponse_nullMissesRequiredFields(t *testing.T) {
	t.Parallel()

	err := responseErr[heartbeat.Response](t, jsonNull)
	requireFault(
		t, err, fieldCurrentTime,
		ocpp201j.ErrorCodeOccurrenceConstraintViolation,
		ruleRequired, "OCPP 2.0.1 Part 2 Messages 1.29.2",
	)
}

func TestDecodeRequest_invalidJSON(t *testing.T) {
	t.Parallel()

	for _, payload := range []string{`{`, ``, `{"a":"` + "\xff" + `"}`} {
		fault := payloadFault(
			t, requestErr[heartbeat.Request](t, payload), "",
			ocpp201j.ErrorCodeFormatViolation,
		)
		if fault.Section != "OCPP 2.0.1 Part 4 section 4.1.2" {
			t.Fatalf(errFmtSection, fault.Section)
		}
	}
}

func TestDecodeResponse_notObject(t *testing.T) {
	t.Parallel()

	for _, payload := range []string{`[]`, `"array"`, `1`, jsonTrue} {
		fault := payloadFault(
			t, responseErr[heartbeat.Response](t, payload), "",
			ocpp201j.ErrorCodeFormatViolation,
		)
		if fault.Section != partFour415 {
			t.Fatalf(errFmtSection, fault.Section)
		}
	}
}

func TestDecodeRequest_extraField(t *testing.T) {
	t.Parallel()

	fault := payloadFault(
		t, requestErr[heartbeat.Request](t, `{"vendor":"X"}`), "vendor",
		ocpp201j.ErrorCodeProtocolError,
	)

	if fault.Section != section9 || fault.Value != `"X"` {
		t.Fatalf("got section %q value %q", fault.Section, fault.Value)
	}
}

func TestDecodeRequest_extraFieldInNestedObject(t *testing.T) {
	t.Parallel()

	err := requestErr[bootnotification.Request](
		t, `{"reason":"PowerUp","chargingStation":`+
			`{"model":"M","vendorName":"V","color":"red"}}`,
	)

	checkFault(
		t, err, "chargingStation.color", ocpp201j.ErrorCodeProtocolError,
	)
}

func TestDecodeRequest_extraFieldsSorted(t *testing.T) {
	t.Parallel()

	err := requestErr[heartbeat.Request](t, `{"b":1,"a":2}`)

	faults := payloadErrors(t, err)
	if faults[firstFault].Field != "a" || faults[secondFault].Field != "b" {
		t.Fatalf(errFmtGot, err)
	}
}

// A Payload of 1 MiB can have hundreds of thousands of faults. The error joins
// the first 100, in the lists and in the fields that no class has.
func TestDecodeRequest_joinsAtMost100Faults(t *testing.T) {
	t.Parallel()

	const (
		want = 100
		many = 150
	)

	var names strings.Builder
	for number := range many {
		_, _ = fmt.Fprintf(&names, `"x%d":1,`, number)
	}

	for name, payload := range map[string]string{
		"items":  `{"eventData":[` + strings.Repeat("{},", many) + `{}]}`,
		"fields": "{" + names.String() + `"y":1}`,
	} {
		err := requestErr[notifyevent.Request](t, payload)
		if got := len(payloadErrors(t, err)); got != want {
			t.Errorf("%s: the error joins %d faults, want %d", name, got, want)
		}
	}
}

func TestDecodeRequest_customDataKeepsOtherProperties(t *testing.T) {
	t.Parallel()

	request, err := ocpp201j.DecodeRequest[heartbeat.Request](
		[]byte(heartbeatWith(`{"vendorId":"org.example","level":3}`)),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	customData := request.CustomData()
	if customData == nil || customData.VendorId().Value() != "org.example" {
		t.Fatalf("got %v", customData)
	}

	if level := string(customData.Properties()["level"]); level != "3" {
		t.Fatalf(errFmtGotWantQ, level, "3")
	}
}

func TestDecodeRequest_customDataOnlyVendorId(t *testing.T) {
	t.Parallel()

	request, err := ocpp201j.DecodeRequest[heartbeat.Request](
		[]byte(heartbeatWith(`{"vendorId":"org.example"}`)),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if properties := request.CustomData().Properties(); properties != nil {
		t.Fatalf("got properties %v, want nil", properties)
	}
}

func TestDecodeRequest_customDataFaults(t *testing.T) {
	t.Parallel()

	tooLong := `"` + strings.Repeat("v", tooLongVendorId) + `"`

	for _, test := range []struct {
		customData, field string
		code              ocpp201j.ErrorCode
	}{
		{`"x"`, "customData", ocpp201j.ErrorCodeTypeConstraintViolation},
		{
			`{"level":3}`, fieldVendorId,
			ocpp201j.ErrorCodeOccurrenceConstraintViolation,
		},
		{
			`{"vendorId":3}`, fieldVendorId,
			ocpp201j.ErrorCodeTypeConstraintViolation,
		},
		{
			`{"vendorId":` + tooLong + objectEnd, fieldVendorId,
			ocpp201j.ErrorCodePropertyConstraintViolation,
		},
	} {
		checkFault(
			t, requestErr[heartbeat.Request](t, heartbeatWith(test.customData)),
			test.field, test.code,
		)
	}
}

func TestDecodeRequest_emptyOptionalField(t *testing.T) {
	t.Parallel()

	for _, empty := range []string{jsonNull, `{}`, `[]`, `{ }`} {
		requireFault(
			t, requestErr[heartbeat.Request](t, heartbeatWith(empty)),
			"customData", ocpp201j.ErrorCodeTypeConstraintViolation,
			"OCPP only allows 1 option: Do no put the field in the "+
				"payload (so null, {} or [] are not allowed for an empty "+
				"field).",
			partFour415,
		)
	}
}

func TestDecodeResponse_wrongJSONType(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ payload, field, rule string }{
		{bootResponseWith(`"300"`), fieldInterval, ruleInteger},
		{bootResponseWith(`1.5`), fieldInterval, ruleInteger},
		{bootResponseWith(`3.25e1`), fieldInterval, ruleInteger},
		{bootResponseWith(tinyNumber), fieldInterval, ruleInteger},
		{bootResponseWith(jsonNull), fieldInterval, ruleInteger},
		{
			strings.Replace(bootResponse, `"2026-12-20T10:00:00Z"`, "5", once),
			fieldCurrentTime, "dateTime",
		},
		{
			strings.Replace(bootResponse, `"Accepted"`, "true", once),
			fieldStatus, "RegistrationStatusEnumType",
		},
		{
			bootResponseWith(`300,"statusInfo":"x"`), "statusInfo",
			"StatusInfoType",
		},
	} {
		requireFault(
			t, responseErr[bootnotification.Response](t, test.payload),
			test.field, ocpp201j.ErrorCodeTypeConstraintViolation,
			test.rule, sectionBootResponse,
		)
	}
}

func TestDecodeResponse_integerOutOfRange(t *testing.T) {
	t.Parallel()

	for _, interval := range []string{
		"2147483648", "-2147483649", "2147483648.0", "1e30", "-1e30",
		"1e99999999999999999999",
	} {
		requireFault(
			t,
			responseErr[bootnotification.Response](
				t, bootResponseWith(interval),
			),
			fieldInterval, ocpp201j.ErrorCodePropertyConstraintViolation,
			"32 bit (31 bit resolution, 1 sign bit)",
			"OCPP 2.0.1 Part 2 Generic 2.1.4",
		)
	}
}

// The JSON schemas of Part 3 are draft-06, where an integer is a number
// with a zero fractional part.
func TestDecodeResponse_integerWithZeroFraction(t *testing.T) {
	t.Parallel()

	const (
		interval = 300
		zero     = 0
		largest  = math.MaxInt32
		smallest = math.MinInt32
	)

	for _, test := range []struct {
		interval string
		want     int32
	}{
		{"300", interval},
		{"300.0", interval},
		{"3e2", interval},
		{"3.00E+2", interval},
		{"30000e-2", interval},
		{"-0.0", zero},
		{"0e99999999999999999999", zero},
		{"2147483647", largest},
		{"-2147483648", smallest},
	} {
		response, err := ocpp201j.DecodeResponse[bootnotification.Response](
			[]byte(bootResponseWith(test.interval)),
		)
		if err != nil {
			t.Fatalf("%s: %v", test.interval, err)
		}

		if got := response.Interval().Value(); got != test.want {
			t.Fatalf("%s: got %d, want %d", test.interval, got, test.want)
		}
	}
}

func TestDecodeResponse_wrongValue(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ payload, field string }{
		{
			strings.Replace(bootResponse, `"Accepted"`, `"Nope"`, once),
			fieldStatus,
		},
		{
			strings.Replace(
				bootResponse, "2026-12-20T10", "2026-13-20T10", once,
			),
			fieldCurrentTime,
		},
	} {
		fault := payloadFault(
			t, responseErr[bootnotification.Response](t, test.payload),
			test.field, ocpp201j.ErrorCodePropertyConstraintViolation,
		)

		_, isTypes := errors.AsType[*types.ValidationError](fault)
		if !isTypes {
			t.Fatalf("expected a *ValidationError, got %v", fault.Err)
		}
	}
}

func TestDecodeResponse_severalFaults(t *testing.T) {
	t.Parallel()

	err := responseErr[bootnotification.Response](
		t, `{"interval":"x","status":"Accepted"}`,
	)

	faults := payloadErrors(t, err)
	if len(faults) != twoFaults ||
		faults[firstFault].Field != fieldCurrentTime ||
		faults[secondFault].Field != fieldInterval {
		t.Fatalf(errFmtGot, err)
	}
}

func TestDecodeRequest_listFaults(t *testing.T) {
	t.Parallel()

	hashData := `{"hashAlgorithm":"SHA256","issuerNameHash":"A",` +
		`"issuerKeyHash":"A","serialNumber":"A","responderURL":"A"}`
	five := strings.TrimSuffix(
		strings.Repeat(hashData+comma, tooManyHashData), comma,
	)
	start := `{"idToken":` + idToken + `,"iso15118CertificateHashData":`

	requireFault(
		t, requestErr[authorize.Request](t, start+"["+five+"]}"),
		"iso15118CertificateHashData",
		ocpp201j.ErrorCodeOccurrenceConstraintViolation,
		"0..4", "OCPP 2.0.1 Part 2 Messages 1.1.1",
	)

	requireFault(
		t, requestErr[authorize.Request](t, start+hashData+"}"),
		"iso15118CertificateHashData",
		ocpp201j.ErrorCodeTypeConstraintViolation,
		"OCSPRequestDataType", "OCPP 2.0.1 Part 2 Messages 1.1.1",
	)

	checkFault(
		t,
		requestErr[authorize.Request](
			t, start+"["+hashData+comma+
				strings.Replace(hashData, "SHA256", "MD5", once)+"]}",
		),
		"iso15118CertificateHashData[1].hashAlgorithm",
		ocpp201j.ErrorCodePropertyConstraintViolation,
	)
}

func TestDecodeResponse_listItemFault(t *testing.T) {
	t.Parallel()

	requireFault(
		t,
		responseErr[authorize.Response](
			t, authorizeResponse+`{"status":"Accepted","evseId":[1,"2"]}}`,
		),
		"idTokenInfo.evseId[1]", ocpp201j.ErrorCodeTypeConstraintViolation,
		ruleInteger, sectionIdTokenInfo,
	)
}

func TestDecodeResponse_missingFieldInClass(t *testing.T) {
	t.Parallel()

	requireFault(
		t, responseErr[authorize.Response](t, authorizeResponse+`{}}`),
		"idTokenInfo.status",
		ocpp201j.ErrorCodeOccurrenceConstraintViolation,
		ruleRequired, sectionIdTokenInfo,
	)
}

func TestDecodeResponse_classRule(t *testing.T) {
	t.Parallel()

	fault := payloadFault(
		t,
		responseErr[authorize.Response](
			t, authorizeResponse+`{"status":"Accepted",`+
				`"language1":"en","language2":"en"}}`,
		),
		"idTokenInfo.language2",
		ocpp201j.ErrorCodePropertyConstraintViolation,
	)

	if fault.Section != sectionIdTokenInfo {
		t.Fatalf(errFmtSection, fault.Section)
	}
}

func TestDecodeRequest_messageRule(t *testing.T) {
	t.Parallel()

	fault := payloadFault(
		t,
		requestErr[sendlocallist.Request](
			t, `{"versionNumber":1,"updateType":"Full",`+
				`"localAuthorizationList":[{"idToken":`+idToken+`}]}`,
		),
		"localAuthorizationList[0].idTokenInfo",
		ocpp201j.ErrorCodeOccurrenceConstraintViolation,
	)

	// Datatypes 2.4 states the rule: "Required when UpdateType is Full".
	if fault.Section != "OCPP 2.0.1 Part 2 Datatypes 2.4" {
		t.Fatalf(errFmtSection, fault.Section)
	}
}

func TestDecodeRequest_anyType(t *testing.T) {
	t.Parallel()

	for _, data := range []string{`"vendor text"`, `12`, `{"a":[1]}`, `false`} {
		request, err := ocpp201j.DecodeRequest[datatransfer.Request](
			[]byte(`{"vendorId":"org.example","data":` + data + objectEnd),
		)
		if err != nil {
			t.Fatalf(errFmtUnexpected, err)
		}

		if string(request.Data()) != data {
			t.Fatalf(errFmtGotWantQ, request.Data(), data)
		}
	}

	checkFault(
		t,
		requestErr[datatransfer.Request](
			t, `{"vendorId":"org.example","data":null}`,
		),
		"data", ocpp201j.ErrorCodeTypeConstraintViolation,
	)
}

func TestEncodeResponse_zeroValue(t *testing.T) {
	t.Parallel()

	data, err := ocpp201j.EncodeResponse(bootnotification.Response{})
	if data != nil {
		t.Fatalf("got %s, want nil", data)
	}

	requireFault(
		t, err, fieldStatus, ocpp201j.ErrorCodeOccurrenceConstraintViolation,
		"Required. This contains whether the Charging Station has been "+
			"registered within the CSMS.",
		sectionBootResponse,
	)
}

func TestEncodeRequest_leavesOutEmptyFields(t *testing.T) {
	t.Parallel()

	request := heartbeat.NewRequest(heartbeat.RequestFields{CustomData: nil})

	data, err := ocpp201j.EncodeRequest(request)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if string(data) != emptyObject {
		t.Fatalf(errFmtGotWantQ, data, emptyObject)
	}
}

func TestEncodeRequest_customDataVendorIdWins(t *testing.T) {
	t.Parallel()

	vendorId, err := types.NewString255(vendorName)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	customData := types.NewCustomDataType(types.CustomDataTypeFields{
		VendorId: vendorId,
		Properties: map[string]json.RawMessage{
			"vendorId": json.RawMessage(`"other"`),
		},
	})
	request := heartbeat.NewRequest(
		heartbeat.RequestFields{CustomData: &customData},
	)

	data, err := ocpp201j.EncodeRequest(request)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	want := `{"customData":{"vendorId":"org.example"}}`
	if string(data) != want {
		t.Fatalf(errFmtGotWantQ, data, want)
	}
}
