//go:build !functional && !integration

package ocpp201j_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpp201j"
	"github.com/evcorehq/ocpp201messages/customerinformation"
	"github.com/evcorehq/ocpp201messages/setvariablemonitoring"
)

const (
	// customerRequest is a CustomerInformationRequest.
	customerRequest = `{"requestId":1,"report":true,"clear":false}`
	// monitoringRequest is a SetVariableMonitoringRequest whose value is
	// replaced by the tests.
	monitoringRequest = `{"setMonitoringData":[{"value":VALUE,` +
		`"type":"UpperThreshold","severity":1,` +
		`"component":{"name":"EVSE"},"variable":{"name":"Power"}}]}`
	// fieldValue is the decimal of monitoringRequest.
	fieldValue = "setMonitoringData[0].value"
	// sectionMonitoringData is the section of SetMonitoringDataType.
	sectionMonitoringData = "OCPP 2.0.1 Part 2 Datatypes 2.42"
)

// monitoringWith returns monitoringRequest with the value text value.
func monitoringWith(value string) string {
	return strings.Replace(monitoringRequest, "VALUE", value, once)
}

func TestDecodeRequest_boolean(t *testing.T) {
	t.Parallel()

	request, err := ocpp201j.DecodeRequest[customerinformation.Request](
		[]byte(customerRequest),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if !request.Report() || request.Clear() {
		t.Fatalf("got report %v clear %v", request.Report(), request.Clear())
	}

	for _, value := range []string{`"true"`, `1`, jsonNull} {
		requireFault(
			t,
			requestErr[customerinformation.Request](
				t, strings.Replace(customerRequest, "true", value, once),
			),
			"report", ocpp201j.ErrorCodeTypeConstraintViolation,
			"boolean", "OCPP 2.0.1 Part 2 Messages 1.12.1",
		)
	}
}

func TestDecodeRequest_decimal(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ value, want string }{
		{"16.5", "16.5"},
		{"-2", "-2"},
		{"1.5e1", "15"},
		{"25E-1", "2.5"},
	} {
		request, err := ocpp201j.DecodeRequest[setvariablemonitoring.Request](
			[]byte(monitoringWith(test.value)),
		)
		if err != nil {
			t.Fatalf(errFmtUnexpected, err)
		}

		got := request.SetMonitoringData()[firstFault].Value().String()
		if got != test.want {
			t.Fatalf(errFmtGotWantQ, got, test.want)
		}
	}
}

func TestDecodeRequest_decimalFaults(t *testing.T) {
	t.Parallel()

	for _, value := range []string{`"16.5"`, jsonTrue, jsonNull, `{}`} {
		requireFault(
			t,
			requestErr[setvariablemonitoring.Request](t, monitoringWith(value)),
			fieldValue, ocpp201j.ErrorCodeTypeConstraintViolation,
			"decimal", sectionMonitoringData,
		)
	}

	checkFault(
		t,
		requestErr[setvariablemonitoring.Request](t, monitoringWith("1e999")),
		fieldValue, ocpp201j.ErrorCodePropertyConstraintViolation,
	)
}
