package ocpp201j_test

import (
	"testing"

	"github.com/evcorehq/ocpp201j"
)

// allErrorCodes returns the ErrorCodes of Table 8, in the order of the
// table.
func allErrorCodes() []ocpp201j.ErrorCode {
	return []ocpp201j.ErrorCode{
		ocpp201j.ErrorCodeFormatViolation,
		ocpp201j.ErrorCodeGenericError,
		ocpp201j.ErrorCodeInternalError,
		//nolint:staticcheck // Deprecated by errata, but still in Table 8.
		ocpp201j.ErrorCodeMessageTypeNotSupported,
		ocpp201j.ErrorCodeNotImplemented,
		ocpp201j.ErrorCodeNotSupported,
		ocpp201j.ErrorCodeOccurrenceConstraintViolation,
		ocpp201j.ErrorCodePropertyConstraintViolation,
		ocpp201j.ErrorCodeProtocolError,
		ocpp201j.ErrorCodeRpcFrameworkError,
		ocpp201j.ErrorCodeSecurityError,
		ocpp201j.ErrorCodeTypeConstraintViolation,
	}
}

// tableEight returns the error codes of Table 8 as printed in the spec, in
// the order of the table.
func tableEight() []string {
	return []string{
		"FormatViolation",
		"GenericError",
		"InternalError",
		"MessageTypeNotSupported",
		"NotImplemented",
		"NotSupported",
		"OccurrenceConstraintViolation",
		"PropertyConstraintViolation",
		"ProtocolError",
		"RpcFrameworkError",
		"SecurityError",
		"TypeConstraintViolation",
	}
}

// errorCodeCount is the number of rows of Table 8.
const errorCodeCount = 12

func TestErrorCode_count(t *testing.T) {
	t.Parallel()

	if len(allErrorCodes()) != errorCodeCount {
		t.Fatalf(errFmtGotWant, len(allErrorCodes()), errorCodeCount)
	}
}

func TestErrorCode_wireValues(t *testing.T) {
	t.Parallel()

	wires := tableEight()

	for index, code := range allErrorCodes() {
		wire := wires[index]
		if code.String() != wire || !code.IsValid() {
			t.Errorf(
				"%q: String() = %q, IsValid() = %t",
				wire,
				code,
				code.IsValid(),
			)
		}
	}
}

func TestParseErrorCode_allValues(t *testing.T) {
	t.Parallel()

	wires := tableEight()

	for index, code := range allErrorCodes() {
		wire := wires[index]

		parsed, err := ocpp201j.ParseErrorCode(wire)
		if err != nil || parsed != code {
			t.Errorf("%q: got %q, %v", wire, parsed, err)
		}
	}
}

func TestParseErrorCode_oneSixSpelling(t *testing.T) {
	t.Parallel()

	// OCPP-J 1.6 spelled it "OccurenceConstraintViolation"; Table 8 of
	// OCPP 2.0.1 does not.
	_, err := ocpp201j.ParseErrorCode("OccurenceConstraintViolation")
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestParseErrorCode_formationViolation(t *testing.T) {
	t.Parallel()

	// OCPP-J 1.6 named it "FormationViolation"; Table 8 of OCPP 2.0.1 names
	// it FormatViolation.
	_, err := ocpp201j.ParseErrorCode("FormationViolation")
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestErrorCode_messageTypeNotSupported(t *testing.T) {
	t.Parallel()

	// Errata 2026-09, item 4.2, deprecates it, but Table 8 still lists it.
	//nolint:staticcheck // The test checks the deprecated value.
	if !ocpp201j.ErrorCodeMessageTypeNotSupported.IsValid() {
		t.Fatal(`"MessageTypeNotSupported" must stay valid`)
	}
}

func TestParseErrorCode_caseSensitive(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.ParseErrorCode("notsupported")
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestParseErrorCode_empty(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.ParseErrorCode("")
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestErrorCode_IsValid_unknown(t *testing.T) {
	t.Parallel()

	if ocpp201j.ErrorCode("MadeUpError").IsValid() {
		t.Fatal(`"MadeUpError" must not be valid`)
	}
}
