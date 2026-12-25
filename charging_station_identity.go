package ocpp201j

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingStationIdentity)(nil)

// ErrInvalidChargingStationIdentity is the sentinel error for a Charging
// Station identity that breaks a rule of OCPP 2.0.1 Part 4, section 3.1.1.
// [NewChargingStationIdentity] returns it wrapped in a [*ValidationError].
// Use [errors.Is] to check for it.
var ErrInvalidChargingStationIdentity = errors.New(
	"invalid OCPP-J Charging Station identity",
)

const (
	// fieldChargingStationIdentity is the Field of a [ValidationError]
	// for a Charging Station identity.
	fieldChargingStationIdentity = "ChargingStationIdentity"
	// section311 is the section that states the rules of the identity.
	section311 = "3.1.1"
	// maxChargingStationIdentityLength is the maximum length of the
	// identity, in characters (section 3.1.1).
	maxChargingStationIdentityLength = 48
	// identifierStringMarks are the characters other than letters and
	// digits that identifierString allows (Part 2, Datatypes, Primitive
	// datatypes). The colon is not one of them.
	identifierStringMarks = "*-_=+|@."
	// chargingStationIdentityRule is the text of section 3.1.1.
	chargingStationIdentityRule = "The Charging Station identity datatype " +
		"is identifierString. In addition, the colon \":\" character SHALL " +
		"NOT be used. The maximum length of the Charging Station identity " +
		"is: 48 characters."
)

// ChargingStationIdentity is the Charging Station identity: the "string
// uniquely identifying the Charging Station" that the Charging Station
// appends to the OCPP-J endpoint URL of the CSMS to make its connection
// URL. The identity is also the username of HTTP Basic authentication.
//
// Section 3.1.1 gives its rules: "The Charging Station identity datatype
// is identifierString", which "can only contain characters from the
// following character set: a-z, A-Z, 0-9, '*', '-', '_', '=', '+', '|',
// '@', '.'" (Part 2). "In addition, the colon ":" character SHALL NOT be
// used", and "The maximum length of the Charging Station identity is: 48
// characters." identifierString is case-insensitive, so
// [ChargingStationIdentity.Equal] compares two identities without regard to
// case.
//
// The identity is percent-encoded in the connection URL, as in the
// example of section 3.1.1: "RDAM|123" becomes
// wss://csms.example.com/ocppj/RDAM%7C123. NewChargingStationIdentity
// takes the decoded identity: the application decodes the last segment of
// the path first, for example with [net/url.PathUnescape].
//
// The spec states no minimum length, so the empty string is a valid
// identity, and so is the zero value ChargingStationIdentity{}. Section
// 3.1.1 recommends that the CSMS does not rely on the connection URL alone
// to identify a Charging Station, but checks the identity against the
// authentication credentials; that is the work of the application.
//
// Spec: OCPP 2.0.1 Part 4, section 3.1.1.
type ChargingStationIdentity struct {
	value string
}

// NewChargingStationIdentity returns the [ChargingStationIdentity] with
// the given value. It does not decode percent-encoding.
//
// It returns a [*ValidationError] with Field "ChargingStationIdentity" and
// Section "3.1.1" that wraps [ErrInvalidChargingStationIdentity] if value
// has a character outside the identifierString character set (a colon
// included) or more than 48 characters.
func NewChargingStationIdentity(
	value string,
) (ChargingStationIdentity, error) {
	if utf8.RuneCountInString(value) > maxChargingStationIdentityLength ||
		strings.ContainsFunc(value, notIdentifierString) {
		return ChargingStationIdentity{}, &ValidationError{
			Field:   fieldChargingStationIdentity,
			Value:   value,
			Rule:    chargingStationIdentityRule,
			Section: section311,
			Err:     ErrInvalidChargingStationIdentity,

			MessageType: unknownMessageType,
			MessageId:   nil,
		}
	}

	return ChargingStationIdentity{value: value}, nil
}

// Value returns the identity as a string, as the Charging Station sent it.
func (c ChargingStationIdentity) Value() string {
	return c.value
}

// String returns the identity as a string, as the Charging Station sent
// it.
func (c ChargingStationIdentity) String() string {
	return c.value
}

// Equal reports whether c and other are the same identity. The comparison
// ignores case, because identifierString is a case-insensitive datatype
// (Part 2): "CS001" and "cs001" are the same Charging Station.
func (c ChargingStationIdentity) Equal(other ChargingStationIdentity) bool {
	return strings.EqualFold(c.value, other.value)
}

// notIdentifierString reports whether char is outside the character set of
// identifierString.
func notIdentifierString(char rune) bool {
	switch {
	case char >= 'a' && char <= 'z',
		char >= 'A' && char <= 'Z',
		char >= '0' && char <= '9':
		return false
	default:
		return !strings.ContainsRune(identifierStringMarks, char)
	}
}
