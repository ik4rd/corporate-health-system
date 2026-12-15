package calccore

import (
	"errors"
	"math"
)

const MaxSimulationHorizon = 36

var (
	ErrInvalidCoverage  = errors.New("coverage_rate must be between zero and one")
	ErrInvalidReduction = errors.New("relative_risk_reduction must be between zero and one")
	ErrInvalidHorizon   = errors.New("horizon_months must be between 1 and 36")
)

type SimulationInput struct {
	Counts                map[string]int
	CoverageRate          float64
	RelativeRiskReduction float64
	HorizonMonths         int
}

type SimulationLevel struct {
	RiskLevel     string  `json:"risk_level"`
	RiskLevelText string  `json:"risk_level_text"`
	Count         float64 `json:"count"`
	Rate          float64 `json:"rate"`
}

type SimulationPoint struct {
	Month        int               `json:"month"`
	HighRisk     float64           `json:"high_risk"`
	HighRiskRate float64           `json:"high_risk_rate"`
	Levels       []SimulationLevel `json:"levels"`
}

type SimulationOutput struct {
	Total                 int               `json:"total"`
	BaselineHighRisk      float64           `json:"baseline_high_risk"`
	BaselineHighRiskRate  float64           `json:"baseline_high_risk_rate"`
	ProjectedHighRisk     float64           `json:"projected_high_risk"`
	ProjectedHighRiskRate float64           `json:"projected_high_risk_rate"`
	AbsoluteReductionRate float64           `json:"absolute_reduction_rate"`
	Affected              float64           `json:"affected"`
	Items                 []SimulationPoint `json:"items"`
}

func roundTo(value float64, places int) float64 {
	factor := math.Pow10(places)
	return math.Round(value*factor) / factor
}

func validRate(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0 && value <= 1
}

func SimulatePrevention(input SimulationInput) (SimulationOutput, error) {
	if !validRate(input.CoverageRate) {
		return SimulationOutput{}, ErrInvalidCoverage
	}
	if !validRate(input.RelativeRiskReduction) {
		return SimulationOutput{}, ErrInvalidReduction
	}
	if input.HorizonMonths < 1 || input.HorizonMonths > MaxSimulationHorizon {
		return SimulationOutput{}, ErrInvalidHorizon
	}

	counts := make(map[string]int, len(RiskLevelCodes))
	total := 0
	for _, code := range RiskLevelCodes {
		count := max(input.Counts[code], 0)
		counts[code] = count
		total += count
	}

	baselineHigh := float64(counts["HIGH"] + counts["VERY_HIGH"])
	output := SimulationOutput{
		Total:            total,
		Items:            make([]SimulationPoint, 0, input.HorizonMonths+1),
		BaselineHighRisk: roundTo(baselineHigh, 2),
	}

	if total > 0 {
		output.BaselineHighRiskRate = roundTo(baselineHigh/float64(total), 4)
	}

	output.Affected = roundTo(baselineHigh*input.CoverageRate*input.RelativeRiskReduction, 2)

	rateFor := func(count float64) float64 {
		if total == 0 {
			return 0
		}
		return count / float64(total)
	}

	for month := 0; month <= input.HorizonMonths; month++ {
		progress := float64(month) / float64(input.HorizonMonths)
		factor := input.CoverageRate * input.RelativeRiskReduction * progress
		moved := baselineHigh * factor

		high := baselineHigh - moved
		levels := make([]SimulationLevel, 0, len(RiskLevelCodes))
		for _, code := range RiskLevelCodes {
			count := float64(counts[code])
			switch code {
			case "MODERATE":
				count += moved
			case "HIGH", "VERY_HIGH":
				count *= 1 - factor
			}
			levels = append(levels, SimulationLevel{
				RiskLevel:     code,
				RiskLevelText: RiskLevelLabel(code),
				Count:         roundTo(count, 2),
				Rate:          roundTo(rateFor(count), 4),
			})
		}

		output.Items = append(output.Items, SimulationPoint{
			Month:        month,
			HighRisk:     roundTo(high, 2),
			HighRiskRate: roundTo(rateFor(high), 4),
			Levels:       levels,
		})
	}

	last := output.Items[len(output.Items)-1]
	output.ProjectedHighRisk = last.HighRisk
	output.ProjectedHighRiskRate = last.HighRiskRate
	output.AbsoluteReductionRate = roundTo(output.BaselineHighRiskRate-output.ProjectedHighRiskRate, 4)

	return output, nil
}
