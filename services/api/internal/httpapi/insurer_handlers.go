package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"

	"github.com/wellora/calccore"
	"github.com/wellora/wellora/services/api/internal/store"
)

type scenarioRequest struct {
	ProgramID             *string     `json:"program_id"`
	TargetPopulation      int         `json:"target_population"`
	ParticipationRate     json.Number `json:"participation_rate"`
	EventProbability      json.Number `json:"event_probability"`
	RelativeRiskReduction json.Number `json:"relative_risk_reduction"`
	AverageClaimCostRub   json.Number `json:"average_claim_cost_rub"`
	CostPerParticipantRub json.Number `json:"cost_per_participant_rub"`
}

type scenarioAssumptions struct {
	ProgramID             *string `json:"program_id"`
	TargetPopulation      int     `json:"target_population"`
	ParticipationRate     string  `json:"participation_rate"`
	EventProbability      string  `json:"event_probability"`
	RelativeRiskReduction string  `json:"relative_risk_reduction"`
	AverageClaimCostRub   string  `json:"average_claim_cost_rub"`
	CostPerParticipantRub string  `json:"cost_per_participant_rub"`
}

type scenarioResponse struct {
	calccore.ScenarioResult
	Assumptions scenarioAssumptions `json:"assumptions"`
}

type savedScenarioDTO struct {
	ID        string `json:"id"`
	CreatedAt string `json:"created_at"`
	scenarioResponse
}

type scenarioSummaryDTO struct {
	ID                    string  `json:"id"`
	ProgramID             *string `json:"program_id"`
	CreatedAt             string  `json:"created_at"`
	TargetPopulation      int     `json:"target_population"`
	ParticipationRate     float64 `json:"participation_rate"`
	NetFinancialEffectRub string  `json:"net_financial_effect_rub"`
	ROI                   *string `json:"roi"`
}

func (s *Server) handleCalculateScenario(w http.ResponseWriter, r *http.Request) {
	if _, response, ok := s.readScenario(w, r); ok {
		writeJSON(w, http.StatusOK, response)
	}
}

func (s *Server) readScenario(w http.ResponseWriter, r *http.Request) (calccore.ScenarioInput, scenarioResponse, bool) {
	var request scenarioRequest
	if !decodeJSON(w, r, &request) {
		return calccore.ScenarioInput{}, scenarioResponse{}, false
	}

	input, response, err := request.calculate()
	if err != nil {
		message := err.Error()
		switch err {
		case calccore.ErrInvalidPopulation:
			message = "Численность должна быть от 1 до 2 147 483 647"
		case calccore.ErrInvalidRate:
			message = "Доли и вероятность должны быть от 0 до 1"
		case calccore.ErrNegativeMoney:
			message = "Суммы не могут быть отрицательными"
		case calccore.ErrMoneyOutOfRange:
			message = "Суммы после округления до копеек не должны превышать 999 999 999 999,99 ₽"
		}
		writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", message, nil)
		return calccore.ScenarioInput{}, scenarioResponse{}, false
	}

	if programID := response.Assumptions.ProgramID; programID != nil {
		identity, _ := identityFrom(r.Context())
		exists, err := s.store.HasActiveProgram(r.Context(), identity.OrganizationID, *programID)
		if err != nil {
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось проверить программу", nil)
			return calccore.ScenarioInput{}, scenarioResponse{}, false
		}
		if !exists {
			writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Программа не найдена", map[string]string{
				"program_id": "Неизвестная программа",
			})
			return calccore.ScenarioInput{}, scenarioResponse{}, false
		}
	}

	return input, response, true
}

func (request scenarioRequest) calculate() (calccore.ScenarioInput, scenarioResponse, error) {
	input := calccore.ScenarioInput{TargetPopulation: request.TargetPopulation}
	for _, field := range []struct {
		name   string
		value  json.Number
		target *decimal.Decimal
	}{
		{"participation_rate", request.ParticipationRate, &input.ParticipationRate},
		{"event_probability", request.EventProbability, &input.EventProbability},
		{"relative_risk_reduction", request.RelativeRiskReduction, &input.RelativeRiskReduction},
		{"average_claim_cost_rub", request.AverageClaimCostRub, &input.AverageClaimCost},
		{"cost_per_participant_rub", request.CostPerParticipantRub, &input.CostPerParticipant},
	} {
		if field.value == "" {
			return calccore.ScenarioInput{}, scenarioResponse{}, errors.New("Поле " + field.name + " обязательно")
		}
		value, err := decimal.NewFromString(field.value.String())
		if err != nil {
			return calccore.ScenarioInput{}, scenarioResponse{}, errors.New("Поле " + field.name + " должно быть числом")
		}
		*field.target = value
	}

	result, input, err := calccore.CalculateScenario(input)
	if err != nil {
		return calccore.ScenarioInput{}, scenarioResponse{}, err
	}
	if request.ProgramID != nil && *request.ProgramID == "" {
		request.ProgramID = nil
	}

	return input, scenarioResponse{
		ScenarioResult: result,
		Assumptions: scenarioAssumptions{
			ProgramID:             request.ProgramID,
			TargetPopulation:      input.TargetPopulation,
			ParticipationRate:     input.ParticipationRate.String(),
			EventProbability:      input.EventProbability.String(),
			RelativeRiskReduction: input.RelativeRiskReduction.String(),
			AverageClaimCostRub:   input.AverageClaimCost.StringFixed(2),
			CostPerParticipantRub: input.CostPerParticipant.StringFixed(2),
		},
	}, nil
}

func (s *Server) handleSaveScenario(w http.ResponseWriter, r *http.Request) {
	identity, _ := identityFrom(r.Context())
	input, response, ok := s.readScenario(w, r)
	if !ok {
		return
	}

	payload, err := json.Marshal(response)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось сохранить сценарий", nil)
		return
	}

	id, createdAt, err := s.store.CreateCostScenario(r.Context(), identity.OrganizationID, identity.UserID, response.Assumptions.ProgramID, input, payload)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось сохранить сценарий", nil)
		return
	}

	s.store.RecordAudit(r.Context(), store.Audit{
		OrganizationID: &identity.OrganizationID,
		UserID:         &identity.UserID,
		EventType:      "cost_scenario_created",
		Metadata:       map[string]any{"scenario_id": id},
	})

	writeJSON(w, http.StatusCreated, savedScenarioDTO{
		ID:               id,
		CreatedAt:        store.FormatTime(createdAt),
		scenarioResponse: response,
	})
}

func (s *Server) handleListScenarios(w http.ResponseWriter, r *http.Request) {
	identity, _ := identityFrom(r.Context())
	items, err := s.store.ListCostScenarios(r.Context(), identity.OrganizationID)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить сценарии", nil)
		return
	}

	summaries := make([]scenarioSummaryDTO, 0, len(items))
	for _, item := range items {
		var result calccore.ScenarioResult
		_ = json.Unmarshal(item.ResultJSON, &result)
		summaries = append(summaries, scenarioSummaryDTO{
			ID:                    item.ID,
			ProgramID:             item.ProgramID,
			CreatedAt:             store.FormatTime(item.CreatedAt),
			TargetPopulation:      item.TargetPopulation,
			ParticipationRate:     item.ParticipationRate,
			NetFinancialEffectRub: result.NetFinancialEffect,
			ROI:                   result.ROI,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": summaries})
}

func (s *Server) handleGetScenario(w http.ResponseWriter, r *http.Request) {
	identity, _ := identityFrom(r.Context())
	id := chi.URLParam(r, "id")
	item, err := s.store.GetCostScenario(r.Context(), identity.OrganizationID, id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, r, http.StatusNotFound, "NOT_FOUND", "Сценарий не найден", nil)
		return
	}
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить сценарий", nil)
		return
	}

	var response scenarioResponse
	if err := json.Unmarshal(item.ResultJSON, &response); err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Повреждённые данные сценария", nil)
		return
	}

	writeJSON(w, http.StatusOK, savedScenarioDTO{
		ID:               item.ID,
		CreatedAt:        store.FormatTime(item.CreatedAt),
		scenarioResponse: response,
	})
}
