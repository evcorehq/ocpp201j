package ocpp201j

import (
	"encoding/json"
	"strconv"
	"strings"

	types "github.com/evcorehq/ocpp201types"
)

// typeDecimal is the field type decimal.
const typeDecimal = "decimal"

// decimal reads a field of type decimal: a JSON number. It writes a number
// with an exponent, such as 1.5e1, in decimal notation before it builds the
// [types.Decimal], because JSON allows an exponent and decimal notation does
// not.
func decimal(
	obj *object,
	path string,
	raw json.RawMessage,
) (types.Decimal, bool) {
	var number json.Number

	if !isJSONNumber(raw) || json.Unmarshal(raw, &number) != nil {
		obj.dec.typeFault(path, string(raw), typeDecimal, obj.section)

		return types.Decimal{}, false
	}

	value, err := types.NewDecimal(decimalNotation(string(raw)))
	if err != nil {
		obj.dec.valueFaults(path, string(raw), obj.section, err)

		return value, false
	}

	return value, true
}

// maxExponent is the largest exponent, positive or negative, that
// decimalNotation writes out. A larger exponent would take more memory than
// any decimal of OCPP 2.0.1 needs; decimalNotation returns such a number
// unchanged, and NewDecimal rejects it.
const maxExponent = 100

// noDigits is the position of the decimal point before the first digit.
const noDigits = 0

// exponentMark is the exponent mark of a JSON number in lower case.
const exponentMark = "e"

// decimalNotation returns number, a JSON number, in decimal notation, with
// no exponent. It returns number unchanged if it has no exponent or an
// exponent beyond maxExponent.
func decimalNotation(number string) string {
	mantissa, exponentText, found := strings.Cut(
		strings.ToLower(number), exponentMark,
	)
	if !found {
		return number
	}

	// Zero is zero with every exponent.
	if strings.Trim(mantissa, "-.0") == "" {
		return zeroDigits
	}

	exponent, err := strconv.Atoi(exponentText)
	if err != nil || exponent > maxExponent || exponent < -maxExponent {
		return number
	}

	unsigned, negative := strings.CutPrefix(mantissa, minusMark)

	sign := ""
	if negative {
		sign = minusMark
	}

	integerPart, fractionPart, _ := strings.Cut(unsigned, pointMark)
	digits := integerPart + fractionPart
	point := len(integerPart) + exponent

	switch {
	case point <= noDigits:
		return sign + zeroDigits + pointMark +
			strings.Repeat(zeroDigits, -point) + digits
	case point >= len(digits):
		return sign + digits + strings.Repeat(zeroDigits, point-len(digits))
	default:
		return sign + digits[:point] + pointMark + digits[point:]
	}
}

// optionalDecimal returns value as a JSON number, or nil if value is nil.
func optionalDecimal(value *types.Decimal) *json.Number {
	if value == nil {
		return nil
	}

	number := decimalNumber(*value)

	return &number
}

// decimalNumber returns value as a JSON number. String of a Decimal has the
// form that JSON allows (RFC 8259, section 6).
func decimalNumber(value types.Decimal) json.Number {
	return json.Number(value.String())
}
