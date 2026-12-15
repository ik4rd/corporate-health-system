package httpapi

import "testing"

func TestScenarioRequestReportsTheAssumptionsUsedForCalculation(t *testing.T) {
	noProgram := ""
	request := scenarioRequest{
		ProgramID:             &noProgram,
		TargetPopulation:      4,
		ParticipationRate:     "0.37504",
		EventProbability:      "0.25005",
		RelativeRiskReduction: "0.50005",
		AverageClaimCostRub:   "20.005",
		CostPerParticipantRub: "3.005",
	}
	input, response, err := request.calculate()
	if err != nil {
		t.Fatal(err)
	}
	want := scenarioAssumptions{
		TargetPopulation:      4,
		ParticipationRate:     "0.375",
		EventProbability:      "0.2501",
		RelativeRiskReduction: "0.5001",
		AverageClaimCostRub:   "20.01",
		CostPerParticipantRub: "3.01",
	}
	if response.Assumptions != want {
		t.Errorf("assumptions = %+v, want %+v", response.Assumptions, want)
	}
	if input.ParticipationRate.String() != "0.375" || input.CostPerParticipant.String() != "3.01" {
		t.Errorf("persistence input = %s participation, %s unit cost; want normalized values", input.ParticipationRate, input.CostPerParticipant)
	}
	if response.ProgramCost != "4.52" {
		t.Errorf("program cost = %s, want 4.52", response.ProgramCost)
	}
}

func TestScenarioRequestRejectsMissingMoney(t *testing.T) {
	request := scenarioRequest{
		TargetPopulation:      1,
		ParticipationRate:     "0",
		EventProbability:      "0",
		RelativeRiskReduction: "0",
		AverageClaimCostRub:   "0",
	}
	if _, _, err := request.calculate(); err == nil {
		t.Fatal("expected missing cost_per_participant_rub to fail")
	}
}
