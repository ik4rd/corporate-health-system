package calccore

import (
	"math"
	"testing"
)

func TestSimulatePreventionReducesHighRiskLinearly(t *testing.T) {
	input := SimulationInput{
		Counts: map[string]int{
			"LOW":               40,
			"SLIGHTLY_ELEVATED": 20,
			"MODERATE":          20,
			"HIGH":              15,
			"VERY_HIGH":         5,
		},
		CoverageRate:          0.8,
		RelativeRiskReduction: 0.5,
		HorizonMonths:         10,
	}
	result, err := SimulatePrevention(input)
	if err != nil {
		t.Fatal(err)
	}
	if result.Total != 100 || result.BaselineHighRisk != 20 {
		t.Fatalf("unexpected baseline: %+v", result)
	}
	if result.BaselineHighRiskRate != 0.2 {
		t.Errorf("baseline rate = %v, want 0.2", result.BaselineHighRiskRate)
	}
	if result.ProjectedHighRiskRate != 0.12 {
		t.Errorf("projected rate = %v, want 0.12", result.ProjectedHighRiskRate)
	}
	if math.Abs(result.AbsoluteReductionRate-0.08) > 1e-9 {
		t.Errorf("absolute reduction = %v, want 0.08", result.AbsoluteReductionRate)
	}
	if result.Affected != 8 {
		t.Errorf("affected = %v, want 8", result.Affected)
	}
	if len(result.Items) != 11 {
		t.Fatalf("got %d points, want 11", len(result.Items))
	}
	mid := result.Items[5]
	if mid.Month != 5 || math.Abs(mid.HighRisk-16) > 1e-9 {
		t.Errorf("mid point = %+v, want month 5 high risk 16", mid)
	}
	for _, point := range result.Items {
		sum := 0.0
		for _, level := range point.Levels {
			sum += level.Count
		}
		if math.Abs(sum-100) > 0.02 {
			t.Errorf("month %d count sum = %v, want 100", point.Month, sum)
		}
		moderate := point.Levels[2]
		if point.Month == 10 && math.Abs(moderate.Count-28) > 1e-9 {
			t.Errorf("projected moderate = %v, want 28", moderate.Count)
		}
	}
}

func TestSimulatePreventionZeroEffectStaysFlat(t *testing.T) {
	result, err := SimulatePrevention(SimulationInput{
		Counts:                map[string]int{"LOW": 50, "HIGH": 50},
		CoverageRate:          0,
		RelativeRiskReduction: 1,
		HorizonMonths:         3,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, point := range result.Items {
		if point.HighRiskRate != 0.5 {
			t.Errorf("month %d rate = %v, want 0.5", point.Month, point.HighRiskRate)
		}
	}
	if result.AbsoluteReductionRate != 0 {
		t.Errorf("reduction = %v, want 0", result.AbsoluteReductionRate)
	}
}

func TestSimulatePreventionEmptyDistribution(t *testing.T) {
	result, err := SimulatePrevention(SimulationInput{
		Counts:        map[string]int{},
		CoverageRate:  1,
		HorizonMonths: 6,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Total != 0 || result.ProjectedHighRiskRate != 0 || len(result.Items) != 7 {
		t.Errorf("unexpected empty result: %+v", result)
	}
}

func TestSimulatePreventionValidation(t *testing.T) {
	cases := []struct {
		name  string
		input SimulationInput
		want  error
	}{
		{"negative coverage", SimulationInput{CoverageRate: -0.1, HorizonMonths: 6}, ErrInvalidCoverage},
		{"coverage too large", SimulationInput{CoverageRate: 1.1, HorizonMonths: 6}, ErrInvalidCoverage},
		{"NaN coverage", SimulationInput{CoverageRate: math.NaN(), HorizonMonths: 6}, ErrInvalidCoverage},
		{"bad reduction", SimulationInput{RelativeRiskReduction: 2, HorizonMonths: 6}, ErrInvalidReduction},
		{"zero horizon", SimulationInput{HorizonMonths: 0}, ErrInvalidHorizon},
		{"horizon too large", SimulationInput{HorizonMonths: MaxSimulationHorizon + 1}, ErrInvalidHorizon},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := SimulatePrevention(tc.input); err != tc.want {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}
