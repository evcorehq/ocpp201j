//go:build !functional && !integration

package ocpp201j_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

// longGarbageLength is the length of a long garbage seed.
const longGarbageLength = 1000

// validCodes returns the 12 valid ErrorCode values of Part 4, Table 8.
func validCodes() map[string]bool {
	return map[string]bool{
		"FormatViolation":               true,
		"GenericError":                  true,
		"InternalError":                 true,
		"MessageTypeNotSupported":       true,
		"NotImplemented":                true,
		"NotSupported":                  true,
		"OccurrenceConstraintViolation": true,
		"PropertyConstraintViolation":   true,
		"ProtocolError":                 true,
		"RpcFrameworkError":             true,
		"SecurityError":                 true,
		"TypeConstraintViolation":       true,
	}
}

// errorCodeSeeds returns the valid codes plus case variations, the
// OCPP 1.6 spellings, near-misses and garbage for FuzzParseErrorCode.
func errorCodeSeeds() []string {
	return slices.AppendSeq([]string{
		"notimplemented",
		"NOTIMPLEMENTED",
		"formatviolation",
		"FormationViolation",
		"OccurenceConstraintViolation",
		"NotImplemente",
		"NotImplementedd",
		"Generic Error",
		"Generic_Error",
		"",
		" ",
		"MadeUpError",
		nullSeed,
		"{}",
		strings.Repeat("x", longGarbageLength),
	}, maps.Keys(validCodes()))
}

// FuzzParseErrorCode feeds random strings to ParseErrorCode and verifies:
// never panics, accepts only Table 8 values, rejects everything else,
// round-trips through String().
func FuzzParseErrorCode(f *testing.F) {
	for _, seed := range errorCodeSeeds() {
		f.Add(seed)
	}

	valid := validCodes()

	f.Fuzz(func(t *testing.T, input string) {
		code, err := ocpp201j.ParseErrorCode(input)

		if (err == nil) != valid[input] {
			t.Fatalf(
				"input %q: valid=%t, err=%v",
				input, valid[input], err,
			)
		}

		if err == nil && code.String() != input {
			t.Fatalf(
				"round-trip failed: %q vs %q",
				input, code.String(),
			)
		}
	})
}
