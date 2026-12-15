package httpapi

import (
	"errors"
	"fmt"
	"math"
	"net/http"

	"github.com/wellora/calccore"

	"github.com/wellora/wellora/services/api/internal/store"
)

type simulationRequest struct {
	CoverageRate          *float64 `json:"coverage_rate"`
	RelativeRiskReduction *float64 `json:"relative_risk_reduction"`
	HorizonMonths         *int     `json:"horizon_months"`
}

type simulationAssumptions struct {
	CoverageRate          float64 `json:"coverage_rate"`
	RelativeRiskReduction float64 `json:"relative_risk_reduction"`
	HorizonMonths         int     `json:"horizon_months"`
}

type simulationPointDTO struct {
	Month        string                     `json:"month"`
	MonthOffset  int                        `json:"month_offset"`
	HighRisk     float64                    `json:"high_risk"`
	HighRiskRate float64                    `json:"high_risk_rate"`
	Levels       []calccore.SimulationLevel `json:"levels"`
}

type simulationResponse struct {
	Suppressed            bool                  `json:"suppressed"`
	AsOf                  string                `json:"as_of"`
	Total                 int                   `json:"total"`
	BaselineHighRisk      float64               `json:"baseline_high_risk"`
	BaselineHighRiskRate  float64               `json:"baseline_high_risk_rate"`
	ProjectedHighRisk     float64               `json:"projected_high_risk"`
	ProjectedHighRiskRate float64               `json:"projected_high_risk_rate"`
	AbsoluteReductionRate float64               `json:"absolute_reduction_rate"`
	Affected              float64               `json:"affected"`
	DetailAvailable       bool                  `json:"detail_available"`
	Assumptions           simulationAssumptions `json:"assumptions"`
	Items                 []simulationPointDTO  `json:"items"`
}

func roundRate(value float64) float64 {
	return math.Round(value*10000) / 10000
}

func (s *Server) handleSimulateScenario(w http.ResponseWriter, r *http.Request) {
	identity, _ := identityFrom(r.Context())

	var request simulationRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	if request.CoverageRate == nil || request.RelativeRiskReduction == nil || request.HorizonMonths == nil {
		writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Заполните параметры сценария", nil)
		return
	}

	input := calccore.SimulationInput{
		Counts:                map[string]int{},
		CoverageRate:          *request.CoverageRate,
		RelativeRiskReduction: *request.RelativeRiskReduction,
		HorizonMonths:         *request.HorizonMonths,
	}
	if _, err := calccore.SimulatePrevention(input); err != nil {
		message := "Проверьте параметры сценария"
		switch {
		case errors.Is(err, calccore.ErrInvalidCoverage):
			message = "Охват программы должен быть от 0 до 1"
		case errors.Is(err, calccore.ErrInvalidReduction):
			message = "Снижение риска должно быть от 0 до 1"
		case errors.Is(err, calccore.ErrInvalidHorizon):
			message = fmt.Sprintf("Горизонт должен быть от 1 до %d месяцев", calccore.MaxSimulationHorizon)
		}
		writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", message, nil)
		return
	}

	distribution, denominator, err := s.store.RiskDistribution(r.Context(), identity.OrganizationID, store.AssessmentQuery{})
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить распределение рисков", nil)
		return
	}

	visibility := distributionPayload(distribution, denominator, s.cfg.MinCohortSize)
	dto, ok := visibility.(distributionDTO)
	if !ok {
		if suppression, ok := visibility.(calccore.Suppression); ok {
			writeJSON(w, http.StatusOK, suppression)
			return
		}
		writeJSON(w, http.StatusOK, calccore.EvaluateCohort(denominator, s.cfg.MinCohortSize))
		return
	}
	detailAvailable := false
	if dto.Items != nil {
		detailAvailable = true
		for _, item := range dto.Items {
			input.Counts[item.RiskLevel] = item.Numerator
		}
	} else if dto.HighRisk != nil {
		input.Counts = map[string]int{
			"LOW":  dto.Denominator - dto.HighRisk.Numerator,
			"HIGH": dto.HighRisk.Numerator,
		}
	} else {
		writeJSON(w, http.StatusOK, calccore.Suppression{
			Suppressed: true,
			CohortSize: fmt.Sprintf(">=%d", s.cfg.MinCohortSize),
			Message:    "Недостаточно данных для расчёта сценария.",
		})
		return
	}

	result, err := calccore.SimulatePrevention(input)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось рассчитать сценарий", nil)
		return
	}

	asOf, err := s.store.DataAsOf(r.Context(), identity.OrganizationID)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось рассчитать сценарий", nil)
		return
	}
	start := firstOfMonth(asOf)

	items := make([]simulationPointDTO, 0, len(result.Items))
	for _, point := range result.Items {
		levels := point.Levels
		if !detailAvailable {
			levels = []calccore.SimulationLevel{}
		}
		items = append(items, simulationPointDTO{
			Month:        start.AddDate(0, point.Month, 0).Format("2006-01"),
			MonthOffset:  point.Month,
			HighRisk:     point.HighRisk,
			HighRiskRate: point.HighRiskRate,
			Levels:       levels,
		})
	}

	writeJSON(w, http.StatusOK, simulationResponse{
		AsOf:                  asOf.Format("2006-01-02"),
		Total:                 result.Total,
		BaselineHighRisk:      result.BaselineHighRisk,
		BaselineHighRiskRate:  result.BaselineHighRiskRate,
		ProjectedHighRisk:     result.ProjectedHighRisk,
		ProjectedHighRiskRate: result.ProjectedHighRiskRate,
		AbsoluteReductionRate: result.AbsoluteReductionRate,
		Affected:              result.Affected,
		DetailAvailable:       detailAvailable,
		Assumptions: simulationAssumptions{
			CoverageRate:          roundRate(input.CoverageRate),
			RelativeRiskReduction: roundRate(input.RelativeRiskReduction),
			HorizonMonths:         input.HorizonMonths,
		},
		Items: items,
	})
}
