//go:build !functional && !integration

package ocpp201j_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

// Values for the rules of sections 4.1.2 and 4.1.5 and Table 7.
const (
	// invalidUTF8 is a byte that is never valid in UTF-8.
	invalidUTF8 = "\xff"
	// jsonTrue is the JSON literal true.
	jsonTrue = "true"
	// jsonNull is the JSON literal null.
	jsonNull = "null"
	// spacedObject is an empty object with insignificant whitespace.
	spacedObject = " { } "
	// fieldAction, fieldPayload, fieldErrorDescription and
	// fieldErrorDetails are Fields of a *ValidationError.
	fieldAction           = "Action"
	fieldPayload          = "Payload"
	fieldErrorDescription = "ErrorDescription"
	fieldErrorDetails     = "ErrorDetails"
	// section412 is the section of the UTF-8 rule.
	section412 = "4.1.2"
	// section415 is the section of the Payload rule.
	section415 = "4.1.5"
	// arrayEnd closes a message.
	arrayEnd = "]"
	// threeErrors is the number of errors of a call with three wrong
	// arguments.
	threeErrors = 3
)

// notObjects returns JSON values that are neither an object nor null.
func notObjects() []string {
	return []string{`[]`, `"text"`, `1`, jsonTrue, `false`}
}

func TestParse_invalidUTF8(t *testing.T) {
	t.Parallel()

	for _, data := range []string{
		`[2,"1","Heartbeat",{"a":"` + invalidUTF8 + `"}]`,
		`[3,"` + invalidUTF8 + `",{}]`,
		`[4,"1","GenericError","` + invalidUTF8 + `",{}]`,
	} {
		checkFieldSection(t, parseErr(t, data), fieldMessage, section412)
	}
}

func TestParse_callPayloadNull(t *testing.T) {
	t.Parallel()

	message, err := ocpp201j.Parse([]byte(`[2,"1","Heartbeat",null]`))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	call, isCall := message.(ocpp201j.Call)
	if !isCall || string(call.Payload()) != jsonNull {
		t.Fatalf("got %#v, want a Call with a null Payload", message)
	}
}

func TestParse_callResultPayloadNull(t *testing.T) {
	t.Parallel()

	message, err := ocpp201j.Parse([]byte(`[3,"1",null]`))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	result, isResult := message.(ocpp201j.CallResult)
	if !isResult || string(result.Payload()) != jsonNull {
		t.Fatalf("got %#v, want a CallResult with a null Payload", message)
	}
}

func TestParse_callPayloadNotObject(t *testing.T) {
	t.Parallel()

	for _, payload := range notObjects() {
		err := parseErr(t, `[2,"1","Heartbeat",`+payload+arrayEnd)
		checkFieldSection(t, err, fieldPayload, section415)
	}
}

func TestParse_callResultPayloadNotObject(t *testing.T) {
	t.Parallel()

	for _, payload := range notObjects() {
		err := parseErr(t, `[3,"1",`+payload+arrayEnd)
		checkFieldSection(t, err, fieldPayload, section415)
	}
}

func TestParse_errorDetailsNotObject(t *testing.T) {
	t.Parallel()

	for _, details := range append(notObjects(), jsonNull) {
		err := parseErr(t, `[4,"1","GenericError","",`+details+arrayEnd)
		checkFieldSection(t, err, fieldErrorDetails, section423)
	}
}

func TestParse_callResultReportsMessageIdAndPayload(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[3,1,[]]`)

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != twoErrors {
		t.Fatalf("expected two joined errors, got %v", err)
	}
}

func TestNewMessageId_invalidUTF8(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.NewMessageId(invalidUTF8)
	checkFieldSection(t, err, fieldMessageId, section412)
}

func TestNewCall_actionInvalidUTF8(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.NewCall(
		mustMessageId(t, sampleId),
		ocpp201j.Action(invalidUTF8),
		json.RawMessage(emptyObject),
	)
	checkFieldSection(t, err, fieldAction, section412)
}

func TestNewCall_payloadInvalidUTF8(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.NewCall(
		mustMessageId(t, sampleId),
		ocpp201j.ActionDataTransfer,
		json.RawMessage(`{"data":"`+invalidUTF8+`"}`),
	)
	checkFieldSection(t, err, fieldPayload, section412)
}

func TestNewCall_payloadNullOrSpaced(t *testing.T) {
	t.Parallel()

	for _, payload := range []string{jsonNull, spacedObject} {
		_, err := ocpp201j.NewCall(
			mustMessageId(t, sampleId),
			ocpp201j.ActionHeartbeat,
			json.RawMessage(payload),
		)
		if err != nil {
			t.Fatalf(errFmtUnexpected, err)
		}
	}
}

func TestNewCall_payloadNotObject(t *testing.T) {
	t.Parallel()

	for _, payload := range notObjects() {
		_, err := ocpp201j.NewCall(
			mustMessageId(t, sampleId),
			ocpp201j.ActionHeartbeat,
			json.RawMessage(payload),
		)
		checkFieldSection(t, err, fieldPayload, section415)
	}
}

func TestNewCallResult_payloadNull(t *testing.T) {
	t.Parallel()

	result, err := ocpp201j.NewCallResult(
		mustMessageId(t, sampleId), json.RawMessage(jsonNull),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if string(result.Payload()) != jsonNull {
		t.Fatalf(errFmtGotWantQ, result.Payload(), jsonNull)
	}
}

func TestNewCallResult_payloadNotObject(t *testing.T) {
	t.Parallel()

	for _, payload := range notObjects() {
		_, err := ocpp201j.NewCallResult(
			mustMessageId(t, sampleId), json.RawMessage(payload),
		)
		checkFieldSection(t, err, fieldPayload, section415)
	}
}

func TestNewCallError_descriptionInvalidUTF8(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.NewCallError(
		mustMessageId(t, specErrorId), ocpp201j.ErrorCodeGenericError,
		invalidUTF8, json.RawMessage(emptyObject),
	)
	checkFieldSection(t, err, fieldErrorDescription, section412)
}

func TestNewCallError_detailsNotObject(t *testing.T) {
	t.Parallel()

	for _, details := range append(notObjects(), jsonNull) {
		_, err := ocpp201j.NewCallError(
			mustMessageId(t, specErrorId), ocpp201j.ErrorCodeGenericError, "",
			json.RawMessage(details),
		)
		checkFieldSection(t, err, fieldErrorDetails, section423)
	}
}

func TestNewCallError_detailsSpaced(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.NewCallError(
		mustMessageId(t, specErrorId), ocpp201j.ErrorCodeGenericError, "",
		json.RawMessage(spacedObject),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}
}

func TestNewCallError_reportsThreeErrors(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.NewCallError(
		mustMessageId(t, specErrorId), "MadeUpError", invalidUTF8,
		json.RawMessage(jsonNull),
	)

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != threeErrors {
		t.Fatalf("expected three joined errors, got %v", err)
	}
}

// longDescription returns an ErrorDescription of length characters.
func longDescription(length int) string {
	return strings.Repeat("é", length)
}

// Lengths of an ErrorDescription: string[255] (Table 7).
const (
	maxDescriptionLength     = 255
	tooLongDescriptionLength = 256
)

func TestNewCallError_descriptionMaxLength(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.NewCallError(
		mustMessageId(t, specErrorId), ocpp201j.ErrorCodeGenericError,
		longDescription(maxDescriptionLength), json.RawMessage(emptyObject),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}
}

func TestNewCallError_descriptionTooLong(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.NewCallError(
		mustMessageId(t, specErrorId), ocpp201j.ErrorCodeGenericError,
		longDescription(tooLongDescriptionLength), json.RawMessage(emptyObject),
	)
	checkFieldSection(t, err, fieldErrorDescription, section423)
}

func TestParse_descriptionTooLong(t *testing.T) {
	t.Parallel()

	description, err := json.Marshal(longDescription(tooLongDescriptionLength))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	data := `[4,"1","GenericError",` + string(description) + `,{}]`
	checkFieldSection(t, parseErr(t, data), fieldErrorDescription, section423)
}

func TestParse_messageIdMinusOne(t *testing.T) {
	t.Parallel()

	// Section 4.2.3: "When also the MessageId cannot be read, the CALLERROR
	// SHALL contain "-1" as MessageId."
	message, err := ocpp201j.Parse([]byte(`[4,"-1","RpcFrameworkError","",{}]`))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if got := message.MessageId().Value(); got != "-1" {
		t.Fatalf(errFmtGotWantQ, got, "-1")
	}
}
