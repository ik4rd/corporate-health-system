package calccore

import (
	"math"
	"testing"

	"github.com/shopspring/decimal"
)

func dec(value string) decimal.Decimal {
	return decimal.RequireFromString(value)
}

func TestCalculateScenarioReference(t *testing.T) {
	result, _, err := CalculateScenario(ScenarioInput{
		TargetPopulation:      100,
		ParticipationRate:     dec("0.70"),
		EventProbability:      dec("0.12"),
		RelativeRiskReduction: dec("0.20"),
		AverageClaimCost:      dec("150000"),
		CostPerParticipant:    dec("5000"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Participants.Equal(dec("70")) {
		t.Errorf("participants = %s, want 70", result.Participants)
	}
	if !result.BaselineExpectedEvents.Equal(dec("8.4")) {
		t.Errorf("events = %s, want 8.4", result.BaselineExpectedEvents)
	}
	if result.BaselineExpectedCost != "1260000.00" {
		t.Errorf("baseline cost = %s", result.BaselineExpectedCost)
	}
	if !result.AvoidedEvents.Equal(dec("1.68")) {
		t.Errorf("avoided = %s, want 1.68", result.AvoidedEvents)
	}
	if result.EstimatedCostAvoided != "252000.00" {
		t.Errorf("avoided cost = %s", result.EstimatedCostAvoided)
	}
	if result.ProgramCost != "350000.00" {
		t.Errorf("program cost = %s", result.ProgramCost)
	}
	if result.NetFinancialEffect != "-98000.00" {
		t.Errorf("net effect = %s", result.NetFinancialEffect)
	}
	if result.ROI == nil || *result.ROI != "-0.2800" {
		t.Errorf("roi = %v, want -0.2800", result.ROI)
	}
	if result.Disclaimer == "" {
		t.Error("disclaimer must not be empty")
	}
}

func TestCalculateScenarioZeroProgramCost(t *testing.T) {
	result, _, err := CalculateScenario(ScenarioInput{
		TargetPopulation:      10,
		ParticipationRate:     dec("1"),
		EventProbability:      dec("0.1"),
		RelativeRiskReduction: dec("0.2"),
		AverageClaimCost:      dec("1000"),
		CostPerParticipant:    dec("0"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ROI != nil {
		t.Errorf("roi = %v, want nil", *result.ROI)
	}
	if result.ProgramCost != "0.00" {
		t.Errorf("program cost = %s", result.ProgramCost)
	}
}

func TestCalculateScenarioUsesDatabaseScale(t *testing.T) {
	result, input, err := CalculateScenario(ScenarioInput{
		TargetPopulation:      4,
		ParticipationRate:     dec("0.37504"),
		EventProbability:      dec("0.25005"),
		RelativeRiskReduction: dec("0.50005"),
		AverageClaimCost:      dec("20.005"),
		CostPerParticipant:    dec("3.005"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Participants.Equal(dec("1.5")) {
		t.Errorf("participants = %s, want 1.5", result.Participants)
	}
	if !result.BaselineExpectedEvents.Equal(dec("0.3752")) {
		t.Errorf("baseline events = %s, want 0.3752", result.BaselineExpectedEvents)
	}
	if result.BaselineExpectedCost != "7.51" || result.ProgramCost != "4.52" {
		t.Errorf("baseline cost = %s, program cost = %s, want 7.51 and 4.52", result.BaselineExpectedCost, result.ProgramCost)
	}
	for _, tc := range []struct {
		field string
		got   decimal.Decimal
		want  string
	}{
		{"participation", input.ParticipationRate, "0.3750"},
		{"probability", input.EventProbability, "0.2501"},
		{"reduction", input.RelativeRiskReduction, "0.5001"},
		{"claim cost", input.AverageClaimCost, "20.01"},
		{"unit cost", input.CostPerParticipant, "3.01"},
	} {
		if !tc.got.Equal(dec(tc.want)) {
			t.Errorf("normalized %s = %s, want %s", tc.field, tc.got, tc.want)
		}
	}
}

func TestCalculateScenarioROIAfterNormalizingInputs(t *testing.T) {
	for _, tc := range []struct {
		name, participation, cost, wantROI string
	}{
		{"zero participation", "0.00004", "5.00", ""},
		{"zero unit cost", "0.5000", "0.004", ""},
		{"positive cost displayed as zero", "0.0001", "0.01", "2499.0000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, _, err := CalculateScenario(ScenarioInput{
				TargetPopulation:      10,
				ParticipationRate:     dec(tc.participation),
				EventProbability:      dec("0.5"),
				RelativeRiskReduction: dec("0.5"),
				AverageClaimCost:      dec("100"),
				CostPerParticipant:    dec(tc.cost),
			})
			if err != nil {
				t.Fatal(err)
			}
			if result.ProgramCost != "0.00" {
				t.Errorf("program cost = %s, want 0.00", result.ProgramCost)
			}
			if tc.wantROI == "" {
				if result.ROI != nil {
					t.Errorf("ROI = %s, want nil", *result.ROI)
				}
			} else if result.ROI == nil || *result.ROI != tc.wantROI {
				t.Errorf("ROI = %v, want %s", result.ROI, tc.wantROI)
			}
		})
	}
}

func TestCalculateScenarioAtStorageLimits(t *testing.T) {
	result, input, err := CalculateScenario(ScenarioInput{
		TargetPopulation:      math.MaxInt32,
		ParticipationRate:     dec("1.0000"),
		EventProbability:      dec("0"),
		RelativeRiskReduction: dec("0"),
		AverageClaimCost:      dec("999999999999.994"),
		CostPerParticipant:    dec("0.01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.ProgramCost != "21474836.47" {
		t.Errorf("program cost = %s, want 21474836.47", result.ProgramCost)
	}
	if !input.AverageClaimCost.Equal(dec("999999999999.99")) {
		t.Errorf("normalized claim cost = %s, want 999999999999.99", input.AverageClaimCost)
	}
}

func TestCalculateScenarioValidation(t *testing.T) {
	base := ScenarioInput{
		TargetPopulation:      100,
		ParticipationRate:     dec("0.7"),
		EventProbability:      dec("0.12"),
		RelativeRiskReduction: dec("0.2"),
		AverageClaimCost:      dec("150000"),
		CostPerParticipant:    dec("5000"),
	}
	abovePopulationLimit := int64(math.MaxInt32) + 1
	cases := []struct {
		name   string
		mutate func(*ScenarioInput)
	}{
		{"zero population", func(input *ScenarioInput) { input.TargetPopulation = 0 }},
		{"population exceeds database range", func(input *ScenarioInput) { input.TargetPopulation = int(abovePopulationLimit) }},
		{"rate above one", func(input *ScenarioInput) { input.ParticipationRate = dec("1.2") }},
		{"out of range before rounding", func(input *ScenarioInput) { input.RelativeRiskReduction = dec("1.00001") }},
		{"negative rate", func(input *ScenarioInput) { input.EventProbability = dec("-0.1") }},
		{"negative money", func(input *ScenarioInput) { input.AverageClaimCost = dec("-1") }},
		{"negative money before rounding", func(input *ScenarioInput) { input.CostPerParticipant = dec("-0.001") }},
		{"claim cost exceeds database precision", func(input *ScenarioInput) { input.AverageClaimCost = dec("1000000000000.00") }},
		{"unit cost rounds out of range", func(input *ScenarioInput) { input.CostPerParticipant = dec("999999999999.995") }},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := base
			testCase.mutate(&input)
			if _, _, err := CalculateScenario(input); err == nil {
				t.Error("expected validation error")
			}
		})
	}
}
