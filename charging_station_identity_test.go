//go:build !functional && !integration

package ocpp201j_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201j"
)

const (
	// maxIdentityLength is the maximum length of section 3.1.1.
	maxIdentityLength = 48
	// identityCharacters is every character of identifierString.
	identityCharacters = "abcdefghijklmnopqrstuvwxyz" +
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789*-_=+|@."
	// fieldIdentity is the Field of an identity error.
	fieldIdentity = "ChargingStationIdentity"
	// sectionIdentity is the section of the identity rules.
	sectionIdentity = "3.1.1"
	// sampleIdentity is the identity of example 1 of section 3.1.1.
	sampleIdentity = "CS001"
)

func TestNewChargingStationIdentity_valid(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		sampleIdentity,
		"RDAM|123",
		"",
		strings.Repeat("A", maxIdentityLength),
		identityCharacters[:maxIdentityLength],
		identityCharacters[maxIdentityLength:],
	} {
		identity, err := ocpp201j.NewChargingStationIdentity(value)
		if err != nil {
			t.Fatalf("%q: %v", value, err)
		}

		if identity.Value() != value || identity.String() != value {
			t.Fatalf(errFmtGotWantQ, identity.Value(), value)
		}
	}
}

func TestNewChargingStationIdentity_empty(t *testing.T) {
	t.Parallel()

	// Section 3.1.1 states a maximum and no minimum.
	identity, err := ocpp201j.NewChargingStationIdentity("")
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if identity != (ocpp201j.ChargingStationIdentity{}) {
		t.Fatalf("got %q, want the zero value", identity)
	}
}

func TestNewChargingStationIdentity_invalid(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"RDAM:123",
		strings.Repeat("A", maxIdentityLength+oneMore),
		"RDAM%7C123",
		"CS 001",
		"CS/001",
		"CS" + twoByteCharacter,
		"\xff",
		"CS\x00",
	} {
		_, err := ocpp201j.NewChargingStationIdentity(value)
		checkIdentityError(t, value, err)
	}
}

func TestChargingStationIdentity_Equal(t *testing.T) {
	t.Parallel()

	upper := mustIdentity(t, sampleIdentity)
	lower := mustIdentity(t, strings.ToLower(sampleIdentity))
	other := mustIdentity(t, "CS002")

	if !upper.Equal(lower) || !lower.Equal(upper) {
		t.Fatal("identities that differ only in case must be equal")
	}

	if upper.Equal(other) {
		t.Fatal("different identities must not be equal")
	}
}

func TestChargingStationIdentity_errorText(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.NewChargingStationIdentity("RDAM:123")

	const want = "ChargingStationIdentity: invalid OCPP-J Charging " +
		"Station identity (8 bytes): the Charging Station identity " +
		"datatype is identifierString. In addition, the colon \":\" " +
		"character SHALL NOT be used. The maximum length of the Charging " +
		"Station identity is: 48 characters (OCPP 2.0.1 Part 4 section " +
		"3.1.1)"
	if err == nil || err.Error() != want {
		t.Fatalf(errFmtGotWantQ, err, want)
	}
}

// mustIdentity returns the identity with value, or fails the test.
func mustIdentity(
	t *testing.T,
	value string,
) ocpp201j.ChargingStationIdentity {
	t.Helper()

	identity, err := ocpp201j.NewChargingStationIdentity(value)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	return identity
}

// checkIdentityError fails the test unless err is a *ValidationError of
// section 3.1.1 that wraps ErrInvalidChargingStationIdentity and keeps
// value.
func checkIdentityError(t *testing.T, value string, err error) {
	t.Helper()

	if !errors.Is(err, ocpp201j.ErrInvalidChargingStationIdentity) {
		t.Fatalf("%q: expected ErrInvalidChargingStationIdentity, got %v",
			value, err)
	}

	if errors.Is(err, ocpp201j.ErrInvalidMessage) {
		t.Fatalf("%q: an identity error is not a message error", value)
	}

	validationErr := validationError(t, err)
	if validationErr.Field != fieldIdentity ||
		validationErr.Section != sectionIdentity ||
		validationErr.Value != value {
		t.Fatalf("%q: got %+v", value, validationErr)
	}
}
