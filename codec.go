package ocpp201j

import (
	"encoding/json"
)

// DecodeRequest returns the OCPP 2.0.1 request P in payload, the JSON text
// of the Payload of a [Call]. The application chooses P from the Action of
// the Call.
//
//	call, _ := message.(ocpp201j.Call)
//	if call.Action() == ocpp201j.ActionBootNotification {
//		request, err := ocpp201j.DecodeRequest[bootnotification.Request](
//			call.Payload(),
//		)
//		// ...
//	}
//
// DecodeRequest checks the Payload against the message definition of
// Part 2 and the JSON schemas of Part 3:
//   - The Payload is valid JSON encoded with UTF-8, and a JSON object or
//     null (Part 4, sections 4.1.2 and 4.1.5). null is a Payload with no
//     fields.
//   - It has every required field, and no field that the message does not
//     define, also in nested objects (Part 4, section 9). A customData
//     object needs only vendorId and may hold any other property.
//   - An optional field is left out, never null, {} or [] (section 4.1.5).
//   - Each field has the JSON type of its field type: a string for a
//     string, identifierString, dateTime or enumeration; a number with a
//     zero fractional part for an integer, such as 5, 5.0 or 5e0 (the JSON
//     schemas are draft-06); a number for a decimal; true or false for a
//     boolean; an object for a class; an array for a list.
//   - A list has the number of items that its cardinality allows.
//   - A decimal with an exponent, such as 1.5e1, is read in decimal
//     notation, 15, because JSON allows an exponent and decimal notation
//     does not.
//   - Each value meets the rules of ocpp201types and ocpp201messages.
//
// It returns one error that joins a [*PayloadError] for each field that
// breaks a rule, up to 100 of them. Each one names the ErrorCode of Table 8 for
// the fault and wraps [ErrInvalidMessage].
//
//nolint:ireturn // P is a message type.
func DecodeRequest[P RequestPayload](payload json.RawMessage) (P, error) {
	var result P

	err := decodeTarget(&result, payload)

	return result, err
}

// DecodeResponse returns the OCPP 2.0.1 response P in payload, the JSON
// text of the Payload of a [CallResult]. The application chooses P from the
// Action of the Call that the CallResult answers. It checks the Payload
// as [DecodeRequest] does.
//
//nolint:ireturn // P is a message type.
func DecodeResponse[P ResponsePayload](payload json.RawMessage) (P, error) {
	var result P

	err := decodeTarget(&result, payload)

	return result, err
}

// EncodeRequest returns the JSON text of the OCPP 2.0.1 request payload,
// to use as the Payload of [NewCall]. It writes the fields in the order of
// the tables of Part 2, leaves out each optional field that is not set and
// each optional list that is empty (Part 4, section 4.1.5), and writes
// "{}" for a message with no fields. An optional class or data without a value
// is empty too, so it is left out.
//
// A message built with its constructor always encodes. EncodeRequest
// returns an error that joins a [*PayloadError] for each rule that payload
// breaks only for a value that no constructor returns, such as the zero
// value of bootnotification.Request, whose reason is empty, and for data or
// customData that is not JSON encoded with UTF-8 (Part 4, section 4.1.2). The
// Field of such a fault starts at the data or the customData, not at the
// message.
func EncodeRequest[P RequestPayload](payload P) (json.RawMessage, error) {
	return encodeValue(payload)
}

// EncodeResponse returns the JSON text of the OCPP 2.0.1 response payload,
// to use as the Payload of [NewCallResult]. It writes the payload as
// [EncodeRequest] does.
func EncodeResponse[P ResponsePayload](
	payload P,
) (json.RawMessage, error) {
	return encodeValue(payload)
}

// decodeInto decodes payload, the Payload of a message whose fields section
// of Part 2 defines, into target. read reads the fields of the message,
// and build is the constructor of ocpp201messages. decodeInto calls build
// only when every field is correct.
func decodeInto[F, P any](
	target *P,
	payload json.RawMessage,
	section string,
	read func(obj *object) F,
	build func(F) (P, error),
) error {
	dec := newDecoder()

	obj, isObject := openPayload(dec, payload, section)
	if !isObject {
		return dec.err()
	}

	fields := read(obj)
	obj.finish()

	if dec.count() != noFaults {
		return dec.err()
	}

	value, err := build(fields)
	if err != nil {
		dec.buildFaults("", obj.section, err)

		return dec.err()
	}

	*target = value

	return nil
}

// encodeMessage returns the JSON text of the message with fields, whose
// fields section of Part 2 defines. It first rebuilds the message with
// build, its constructor, and returns the faults that build finds; form
// returns the JSON form of the fields.
func encodeMessage[F, P, J any](
	section string,
	fields F,
	build func(F) (P, error),
	form func(F) J,
) (json.RawMessage, bool, error) {
	_, buildErr := build(fields)

	checkErr := checkBuild(section, buildErr)
	if checkErr != nil {
		return nil, true, checkErr
	}

	data, err := marshalPayload(form(fields))

	return data, true, err
}
