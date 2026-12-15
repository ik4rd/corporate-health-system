package calccore

import (
	"testing"
	"time"
)

func TestBMIPreservesFindriscBoundaries(t *testing.T) {
	cases := []struct {
		name               string
		heightCm, weightKg float64
		want               float64
	}{
		{"below 25", 160, 63.99, 24.99609375},
		{"exactly 25", 160, 64, 25},
		{"above 25", 160, 64.01, 25.00390625},
		{"below 30", 170, 86.69, 29.996539792387544},
		{"exactly 30", 170, 86.70, 30},
		{"above 30", 170, 86.71, 30.003460207612456},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := BMI(&tc.heightCm, &tc.weightKg)
			if got == nil {
				t.Fatal("bmi returned nil for valid measurements")
			}
			if *got != tc.want {
				t.Errorf("bmi(%g, %g) = %.17g, want %.17g", tc.heightCm, tc.weightKg, *got, tc.want)
			}
		})
	}
}

func TestBMINilForMissingMeasurements(t *testing.T) {
	if BMI(nil, ptr(70.0)) != nil || BMI(ptr(170.0), nil) != nil {
		t.Error("bmi must be nil when a measurement is missing")
	}
	height, weight := 0.0, 70.0
	if BMI(&height, &weight) != nil {
		t.Error("bmi must be nil for non-positive height")
	}
}

func TestAgeAt(t *testing.T) {
	birth := dateUTC(1990, 6, 15)
	before := dateUTC(2026, 6, 14)
	onDay := dateUTC(2026, 6, 15)
	after := dateUTC(2026, 6, 16)
	if AgeAt(birth, before) != 35 {
		t.Error("age before birthday must be 35")
	}
	if AgeAt(birth, onDay) != 36 {
		t.Error("age on birthday must be 36")
	}
	if AgeAt(birth, after) != 36 {
		t.Error("age after birthday must be 36")
	}
}

func dateUTC(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
