//go:build !functional && !integration

package ocpp201j_test

import (
	"encoding/json"
	"testing"

	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/bootnotification"
	"github.com/evcorehq/ocpp201messages/clearchargingprofile"
	"github.com/evcorehq/ocpp201messages/datatransfer"
	types "github.com/evcorehq/ocpp201types"
)

// notUTF8 is a JSON string with a byte that is not UTF-8.
const notUTF8 = "\"\xff\""

// value returns the value of a constructor that cannot fail in a test.
//
//nolint:ireturn // T is the type of the value.
func value[T any](t *testing.T, build func(string) (T, error), text string) T {
	t.Helper()

	result, err := build(text)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	return result
}

// customDataWith returns a customData with one other property.
func customDataWith(t *testing.T, name, text string) *types.CustomDataType {
	t.Helper()

	return new(types.NewCustomDataType(types.CustomDataTypeFields{
		VendorId:   value(t, types.NewString255, vendorName),
		Properties: map[string]json.RawMessage{name: json.RawMessage(text)},
	}))
}

// dataTransfer returns a DataTransferRequest with data and customData.
func dataTransfer(
	t *testing.T,
	data string,
	customData *types.CustomDataType,
) datatransfer.Request {
	t.Helper()

	return datatransfer.NewRequest(datatransfer.RequestFields{
		MessageId:  nil,
		Data:       json.RawMessage(data),
		VendorId:   value(t, types.NewString255, vendorName),
		CustomData: customData,
	})
}

// checkEncoded fails the test unless request encodes as want.
func checkEncoded[P ocpp201j.RequestPayload](
	t *testing.T,
	request P,
	want string,
) {
	t.Helper()

	data, err := ocpp201j.EncodeRequest(request)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if string(data) != want {
		t.Errorf(errFmtGotWantQ, data, want)
	}
}

// Section 4.1.5 allows no null, {} or [] for an optional field.
func TestEncodeRequest_leavesOutEmptyData(t *testing.T) {
	t.Parallel()

	const vendorOnly = `{"vendorId":"org.example"}`

	for _, data := range []string{"", "null", "{ }", "[ ]"} {
		checkEncoded(t, dataTransfer(t, data, nil), vendorOnly)
	}

	checkEncoded(
		t, dataTransfer(t, "[0]", nil),
		`{"data":[0],"vendorId":"org.example"}`,
	)
}

// Every field of these classes is optional.
func TestEncodeRequest_leavesOutEmptyClasses(t *testing.T) {
	t.Parallel()

	criteria, err := types.NewClearChargingProfileType(
		types.ClearChargingProfileTypeFields{
			EvseId: nil, ChargingProfilePurpose: nil, StackLevel: nil,
			CustomData: nil,
		},
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	checkEncoded(t, clearchargingprofile.NewRequest(
		clearchargingprofile.RequestFields{
			ChargingProfileId: nil, ChargingProfileCriteria: &criteria,
			CustomData: nil,
		},
	), emptyObject)

	modem := types.NewModemType(
		types.ModemTypeFields{Iccid: nil, Imsi: nil, CustomData: nil},
	)
	station := types.NewChargingStationType(types.ChargingStationTypeFields{
		Model:      value(t, types.NewString20, "M"),
		VendorName: value(t, types.NewString50, "V"),
		Modem:      &modem,

		SerialNumber: nil, FirmwareVersion: nil, CustomData: nil,
	})

	request, err := bootnotification.NewRequest(bootnotification.RequestFields{
		Reason:          types.BootReasonEnumTypePowerUp,
		ChargingStation: station,
		CustomData:      nil,
	})
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	checkEncoded(t, request, `{"reason":"PowerUp",`+
		`"chargingStation":{"model":"M","vendorName":"V"}}`)
}

// encoding/json would write a wrong byte as it is, or as U+FFFD in a name.
func TestEncodeRequest_notUTF8(t *testing.T) {
	t.Parallel()

	const number = "1"

	for field, request := range map[string]datatransfer.Request{
		"data": dataTransfer(t, notUTF8, nil),
		"customData.broken": dataTransfer(
			t, number, customDataWith(t, "broken", "{"),
		),
		"customData.text": dataTransfer(
			t, number, customDataWith(t, "text", notUTF8),
		),
		"customData": dataTransfer(
			t, number, customDataWith(t, "a\xff", number),
		),
	} {
		_, err := ocpp201j.EncodeRequest(request)
		requireFault(
			t, err, field, ocpp201j.ErrorCodeFormatViolation,
			"The whole message consisting of wrapper and payload MUST be "+
				"valid JSON encoded with the UTF-8 (see [RFC3629]) character "+
				"encoding.",
			"OCPP 2.0.1 Part 4 section 4.1.2",
		)
	}
}
