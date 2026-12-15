package calccore

import (
	"errors"
	"math"

	"github.com/shopspring/decimal"
)

const Disclaimer = "Расчёт выполнен по заданным параметрам."

var (
	ErrInvalidPopulation = errors.New("target_population must be between 1 and 2147483647")
	ErrInvalidRate       = errors.New("rate must be between zero and one")
	ErrNegativeMoney     = errors.New("money values must not be negative")
	ErrMoneyOutOfRange   = errors.New("money values must fit numeric(14,2)")
)

type ScenarioInput struct {
	TargetPopulation      int
	ParticipationRate     decimal.Decimal
	EventProbability      decimal.Decimal
	RelativeRiskReduction decimal.Decimal
	AverageClaimCost      decimal.Decimal
	CostPerParticipant    decimal.Decimal
}

type ScenarioResult struct {
	Participants           decimal.Decimal `json:"participants"`
	BaselineExpectedEvents decimal.Decimal `json:"baseline_expected_events"`
	BaselineExpectedCost   string          `json:"baseline_expected_cost_rub"`
	AvoidedEvents          decimal.Decimal `json:"avoided_events"`
	EstimatedCostAvoided   string          `json:"estimated_cost_avoided_rub"`
	ProgramCost            string          `json:"program_cost_rub"`
	NetFinancialEffect     string          `json:"net_financial_effect_rub"`
	ROI                    *string         `json:"roi"`
	Disclaimer             string          `json:"disclaimer"`
}

func CalculateScenario(input ScenarioInput) (ScenarioResult, ScenarioInput, error) {
	if input.TargetPopulation <= 0 || input.TargetPopulation > math.MaxInt32 {
		return ScenarioResult{}, ScenarioInput{}, ErrInvalidPopulation
	}

	one := decimal.NewFromInt(1)
	for _, rate := range []*decimal.Decimal{
		&input.ParticipationRate,
		&input.EventProbability,
		&input.RelativeRiskReduction,
	} {
		if rate.IsNegative() || rate.GreaterThan(one) {
			return ScenarioResult{}, ScenarioInput{}, ErrInvalidRate
		}
		*rate = rate.Round(4)
	}

	moneyLimit := decimal.NewFromInt(1_000_000_000_000)
	for _, amount := range []*decimal.Decimal{&input.AverageClaimCost, &input.CostPerParticipant} {
		if amount.IsNegative() {
			return ScenarioResult{}, ScenarioInput{}, ErrNegativeMoney
		}
		*amount = amount.Round(2)
		if !amount.LessThan(moneyLimit) {
			return ScenarioResult{}, ScenarioInput{}, ErrMoneyOutOfRange
		}
	}

	population := decimal.NewFromInt(int64(input.TargetPopulation))
	participants := population.Mul(input.ParticipationRate)
	baselineEvents := participants.Mul(input.EventProbability)
	baselineCost := baselineEvents.Mul(input.AverageClaimCost)
	avoidedEvents := baselineEvents.Mul(input.RelativeRiskReduction)
	costAvoided := avoidedEvents.Mul(input.AverageClaimCost)
	programCost := participants.Mul(input.CostPerParticipant)
	netEffect := costAvoided.Sub(programCost)

	var roi *string
	if programCost.IsPositive() {
		value := netEffect.Div(programCost).Round(4).StringFixed(4)
		roi = &value
	}

	return ScenarioResult{
		Participants:           participants.Round(4),
		BaselineExpectedEvents: baselineEvents.Round(4),
		BaselineExpectedCost:   baselineCost.StringFixed(2),
		AvoidedEvents:          avoidedEvents.Round(4),
		EstimatedCostAvoided:   costAvoided.StringFixed(2),
		ProgramCost:            programCost.StringFixed(2),
		NetFinancialEffect:     netEffect.StringFixed(2),
		ROI:                    roi,
		Disclaimer:             Disclaimer,
	}, input, nil
}
