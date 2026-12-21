//go:build !functional && !integration

package ocpp201j_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

const (
	// identifierStringMarks are the characters other than letters and
	// digits of identifierString (Part 2).
	identifierStringMarks = "*-_=+|@."
)

// FuzzNewChargingStationIdentity feeds random strings to
// NewChargingStationIdentity and verifies: never panics, accepts only the
// identifierString characters (no colon) up to 48 characters, and
// round-trips through String().
func FuzzNewChargingStationIdentity(f *testing.F) {
	for _, seed := range []string{
		"CS001",
		"RDAM|123",
		"RDAM%7C123",
		"RDAM:123",
		"",
		strings.Repeat(oneCharacter, maxIdentityLength),
		strings.Repeat(oneCharacter, maxIdentityLength+oneMore),
		"ñ",
		"\xff",
		nullSeed,
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		identity, err := ocpp201j.NewChargingStationIdentity(input)

		shouldBeValid := len(input) <= maxIdentityLength &&
			!strings.ContainsFunc(input, notIdentifierString)

		if (err == nil) != shouldBeValid {
			t.Fatalf("input %q: valid=%t, err=%v", input, shouldBeValid, err)
		}

		if err == nil && identity.String() != input {
			t.Fatalf("round-trip failed: %q vs %q", input, identity.String())
		}
	})
}

// notIdentifierString reports whether char is outside the character set
// of identifierString.
func notIdentifierString(char rune) bool {
	isLetter := (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
	isDigit := char >= '0' && char <= '9'

	return !isLetter && !isDigit &&
		!strings.ContainsRune(identifierStringMarks, char)
}
