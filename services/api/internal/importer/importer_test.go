package importer

import "testing"

func TestRejectNonFiniteMeasurements(t *testing.T) {
	for _, value := range []string{"NaN", "+Inf", "-Inf"} {
		if _, err := floatPtr(value); err == nil {
			t.Errorf("accepted measurement %s", value)
		}
	}
}
