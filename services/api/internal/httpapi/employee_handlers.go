package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/wellora/calccore"

	"github.com/wellora/wellora/services/api/internal/domain"
	"github.com/wellora/wellora/services/api/internal/store"
)

const riskDisclaimer = "Оценка рассчитана по шкале FINDRISC."

type memberDTO struct {
	ID                string   `json:"id"`
	ExternalID        string   `json:"external_id"`
	MemberType        string   `json:"member_type"`
	Relation          string   `json:"relation"`
	Department        *string  `json:"department"`
	Sex               string   `json:"sex"`
	BirthDate         string   `json:"birth_date"`
	AgeYears          int      `json:"age_years"`
	HeightCm          *float64 `json:"height_cm"`
	WeightKg          *float64 `json:"weight_kg"`
	WaistCm           *float64 `json:"waist_cm"`
	CoverageStartedAt string   `json:"coverage_started_at"`
}

func toMemberDTO(member domain.Member) memberDTO {
	return memberDTO{
		ID:                member.ID,
		ExternalID:        member.ExternalID,
		MemberType:        member.MemberType,
		Relation:          member.Relation,
		Department:        member.Department,
		Sex:               member.Sex,
		BirthDate:         member.BirthDate.Format("2006-01-02"),
		AgeYears:          calccore.AgeAt(member.BirthDate, time.Now()),
		HeightCm:          member.HeightCm,
		WeightKg:          member.WeightKg,
		WaistCm:           member.WaistCm,
		CoverageStartedAt: member.CoverageStart.Format("2006-01-02"),
	}
}

type surveyDTO struct {
	ID                     string  `json:"id"`
	SurveyType             string  `json:"survey_type"`
	Status                 string  `json:"status"`
	PhysicalActivity30Min  *bool   `json:"physical_activity_30_min_daily"`
	VegetablesFruitDaily   *bool   `json:"vegetables_fruit_daily"`
	HypertensionMedication *bool   `json:"hypertension_medication"`
	PreviousHighGlucose    *bool   `json:"previous_high_glucose"`
	FamilyHistoryDiabetes  *string `json:"family_history_diabetes"`
	Smoking                *bool   `json:"smoking"`
	CompletedAt            *string `json:"completed_at"`
	UpdatedAt              string  `json:"updated_at"`
}

func toSurveyDTO(survey domain.Survey) surveyDTO {
	return surveyDTO{
		ID:                     survey.ID,
		SurveyType:             survey.SurveyType,
		Status:                 survey.Status,
		PhysicalActivity30Min:  survey.PhysicalActivity30Min,
		VegetablesFruitDaily:   survey.VegetablesFruitDaily,
		HypertensionMedication: survey.HypertensionMedication,
		PreviousHighGlucose:    survey.PreviousHighGlucose,
		FamilyHistoryDiabetes:  survey.FamilyHistoryDiabetes,
		Smoking:                survey.Smoking,
		CompletedAt:            formatTimePtr(survey.CompletedAt),
		UpdatedAt:              store.FormatTime(survey.UpdatedAt),
	}
}

type riskFactorDTO struct {
	Code       string          `json:"code"`
	LabelRU    string          `json:"label_ru"`
	Value      json.RawMessage `json:"value"`
	Points     int             `json:"points"`
	Modifiable bool            `json:"modifiable"`
	SortOrder  int             `json:"sort_order"`
}

type riskDTO struct {
	ID               string          `json:"id"`
	Model            string          `json:"model"`
	ModelVersion     string          `json:"model_version"`
	AssessedAt       string          `json:"assessed_at"`
	Status           string          `json:"status"`
	Score            *int            `json:"score"`
	RiskLevel        *string         `json:"risk_level"`
	RiskLevelText    *string         `json:"risk_level_text"`
	DataCompleteness float64         `json:"data_completeness"`
	MissingFields    []string        `json:"missing_fields"`
	Factors          []riskFactorDTO `json:"factors"`
	Disclaimer       string          `json:"disclaimer"`
}

func toRiskDTO(assessment domain.RiskAssessment, factors []domain.RiskFactor) riskDTO {
	missing := missingFields(assessment.InputSnapshot)
	items := make([]riskFactorDTO, 0, len(factors))
	for _, factor := range factors {
		items = append(items, riskFactorDTO{
			Code:       factor.Code,
			LabelRU:    factor.LabelRU,
			Value:      factor.ValueJSON,
			Points:     factor.Points,
			Modifiable: factor.Modifiable,
			SortOrder:  factor.SortOrder,
		})
	}

	var levelText *string
	if assessment.RiskLevel != nil {
		text := calccore.RiskLevelLabel(*assessment.RiskLevel)
		levelText = &text
	}

	return riskDTO{
		ID:               assessment.ID,
		Model:            assessment.Model,
		ModelVersion:     assessment.ModelVersion,
		AssessedAt:       store.FormatTime(assessment.AssessedAt),
		Status:           assessment.Status,
		Score:            assessment.Score,
		RiskLevel:        assessment.RiskLevel,
		RiskLevelText:    levelText,
		DataCompleteness: assessment.DataCompleteness,
		MissingFields:    missing,
		Factors:          items,
		Disclaimer:       riskDisclaimer,
	}
}

func missingFields(raw json.RawMessage) []string {
	var snapshot struct {
		MissingFields []string `json:"missing_fields"`
	}
	if err := json.Unmarshal(raw, &snapshot); err != nil || snapshot.MissingFields == nil {
		return []string{}
	}

	return snapshot.MissingFields
}

func (s *Server) employeeMemberID(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	identity, ok := identityFrom(r.Context())
	if !ok || identity.MemberID == nil {
		writeError(w, r, http.StatusForbidden, "FORBIDDEN", "Учётная запись не связана с участником", nil)
		return "", "", false
	}

	return identity.OrganizationID, *identity.MemberID, true
}

func (s *Server) handleEmployeeProfile(w http.ResponseWriter, r *http.Request) {
	organizationID, memberID, ok := s.employeeMemberID(w, r)
	if !ok {
		return
	}

	member, err := s.store.GetMember(r.Context(), organizationID, memberID)
	if err != nil {
		writeError(w, r, http.StatusNotFound, "NOT_FOUND", "Профиль не найден", nil)
		return
	}

	writeJSON(w, http.StatusOK, toMemberDTO(member))
}

type profileUpdateInput struct {
	HeightCm *float64 `json:"height_cm"`
	WeightKg *float64 `json:"weight_kg"`
	WaistCm  *float64 `json:"waist_cm"`
}

func validateMeasurement(w http.ResponseWriter, r *http.Request, name string, value *float64, min, max float64) bool {
	if value == nil {
		return true
	}
	if *value < min || *value > max {
		writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Проверьте введённые данные", map[string]string{
			name: fmt.Sprintf("Значение должно быть от %g до %g", min, max),
		})
		return false
	}
	return true
}

func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	organizationID, memberID, ok := s.employeeMemberID(w, r)
	if !ok {
		return
	}
	var input profileUpdateInput
	if !decodeJSON(w, r, &input) {
		return
	}
	if !validateMeasurement(w, r, "height_cm", input.HeightCm, 50, 250) ||
		!validateMeasurement(w, r, "weight_kg", input.WeightKg, 20, 400) ||
		!validateMeasurement(w, r, "waist_cm", input.WaistCm, 30, 250) {
		return
	}
	member, err := s.store.UpdateMemberMeasurements(r.Context(), organizationID, memberID, input.HeightCm, input.WeightKg, input.WaistCm)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось обновить профиль", nil)
		return
	}
	s.store.RecordAudit(r.Context(), store.Audit{
		OrganizationID: &organizationID,
		EventType:      "profile_updated",
		Metadata:       map[string]any{"member_id": memberID},
	})
	writeJSON(w, http.StatusOK, toMemberDTO(member))
}

func (s *Server) handleEmployeeFamily(w http.ResponseWriter, r *http.Request) {
	organizationID, memberID, ok := s.employeeMemberID(w, r)
	if !ok {
		return
	}

	members, err := s.store.GetFamily(r.Context(), organizationID, memberID)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить семью", nil)
		return
	}

	items := make([]memberDTO, 0, len(members))
	for _, member := range members {
		items = append(items, toMemberDTO(member))
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleGetSurvey(w http.ResponseWriter, r *http.Request) {
	_, memberID, ok := s.employeeMemberID(w, r)
	if !ok {
		return
	}

	survey, err := s.store.LatestSurvey(r.Context(), memberID)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, map[string]any{"survey": nil})
		return
	}

	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить анкету", nil)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"survey": toSurveyDTO(survey)})
}

type surveyInput struct {
	PhysicalActivity30Min  *bool   `json:"physical_activity_30_min_daily"`
	VegetablesFruitDaily   *bool   `json:"vegetables_fruit_daily"`
	HypertensionMedication *bool   `json:"hypertension_medication"`
	PreviousHighGlucose    *bool   `json:"previous_high_glucose"`
	FamilyHistoryDiabetes  *string `json:"family_history_diabetes"`
	Smoking                *bool   `json:"smoking"`
}

func (s *Server) handlePutSurvey(w http.ResponseWriter, r *http.Request) {
	organizationID, memberID, ok := s.employeeMemberID(w, r)
	if !ok {
		return
	}

	var input surveyInput
	if !decodeJSON(w, r, &input) {
		return
	}

	if input.FamilyHistoryDiabetes != nil {
		switch *input.FamilyHistoryDiabetes {
		case "NONE", "SECOND_DEGREE", "FIRST_DEGREE":
		default:
			writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Проверьте введённые данные", map[string]string{
				"family_history_diabetes": "Выберите допустимое значение",
			})
			return
		}
	}

	survey, err := s.store.UpsertDraft(r.Context(), memberID, store.SurveyFields{
		PhysicalActivity30Min:  input.PhysicalActivity30Min,
		VegetablesFruitDaily:   input.VegetablesFruitDaily,
		HypertensionMedication: input.HypertensionMedication,
		PreviousHighGlucose:    input.PreviousHighGlucose,
		FamilyHistoryDiabetes:  input.FamilyHistoryDiabetes,
		Smoking:                input.Smoking,
	})
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось сохранить анкету", nil)
		return
	}

	s.store.RecordAudit(r.Context(), store.Audit{
		OrganizationID: &organizationID,
		EventType:      "survey_saved",
		Metadata:       map[string]any{"survey_id": survey.ID},
	})

	writeJSON(w, http.StatusOK, map[string]any{"survey": toSurveyDTO(survey)})
}

func (s *Server) handleCompleteSurvey(w http.ResponseWriter, r *http.Request) {
	organizationID, memberID, ok := s.employeeMemberID(w, r)
	if !ok {
		return
	}

	survey, err := s.store.CompleteLatestDraft(r.Context(), memberID)
	if errors.Is(err, store.ErrNoDraft) {
		writeError(w, r, http.StatusConflict, "NO_DRAFT", "Нет черновика анкеты для завершения", nil)
		return
	}
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось завершить анкету", nil)
		return
	}

	s.store.RecordAudit(r.Context(), store.Audit{
		OrganizationID: &organizationID,
		EventType:      "survey_completed",
		Metadata:       map[string]any{"survey_id": survey.ID},
	})

	writeJSON(w, http.StatusOK, map[string]any{"survey": toSurveyDTO(survey)})
}

type wearableSummary struct {
	Days                int  `json:"days"`
	AverageSteps        int  `json:"average_steps"`
	AverageSleepMinutes *int `json:"average_sleep_minutes"`
	AverageRestingHeart *int `json:"average_resting_heart_rate"`
}

func (s *Server) handleWearables(w http.ResponseWriter, r *http.Request) {
	_, memberID, ok := s.employeeMemberID(w, r)
	if !ok {
		return
	}

	from, to, ok := parseDateRange(w, r, nil)
	if !ok {
		return
	}

	items, err := s.store.ListWearable(r.Context(), memberID, from, to)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить данные носимого устройства", nil)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":   items,
		"summary": summarizeWearable(items),
	})
}

func summarizeWearable(items []store.WearableDay) wearableSummary {
	summary := wearableSummary{Days: len(items)}
	if len(items) == 0 {
		return summary
	}

	steps := 0
	sleepTotal := 0
	sleepCount := 0
	heartTotal := 0
	heartCount := 0

	for _, item := range items {
		steps += item.Steps
		if item.SleepMinutes != nil {
			sleepTotal += *item.SleepMinutes
			sleepCount++
		}
		if item.RestingHeartRate != nil {
			heartTotal += *item.RestingHeartRate
			heartCount++
		}
	}

	summary.AverageSteps = steps / len(items)
	if sleepCount > 0 {
		value := sleepTotal / sleepCount
		summary.AverageSleepMinutes = &value
	}
	if heartCount > 0 {
		value := heartTotal / heartCount
		summary.AverageRestingHeart = &value
	}

	return summary
}

func (s *Server) handleObservations(w http.ResponseWriter, r *http.Request) {
	_, memberID, ok := s.employeeMemberID(w, r)
	if !ok {
		return
	}

	from, to, ok := parseDateRange(w, r, nil)
	if !ok {
		return
	}

	items, err := s.store.ListObservations(r.Context(), memberID, r.URL.Query().Get("type"), from, to)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить наблюдения", nil)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleCalculateRisk(w http.ResponseWriter, r *http.Request) {
	organizationID, memberID, ok := s.employeeMemberID(w, r)
	if !ok {
		return
	}

	result, err := s.risks.CalculateLatest(r.Context(), organizationID, memberID, time.Now().UTC())
	if err != nil {
		s.log.Error("risk calculation failed", "request_id", w.Header().Get("X-Request-ID"))
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось рассчитать риск", nil)
		return
	}

	s.store.RecordAudit(r.Context(), store.Audit{
		OrganizationID: &organizationID,
		EventType:      "risk_calculated",
		Metadata:       map[string]any{"status": result.Assessment.Status, "assessment_id": result.Assessment.ID},
	})

	writeJSON(w, http.StatusOK, toRiskDTO(result.Assessment, result.Factors))
}

func (s *Server) handleLatestRisk(w http.ResponseWriter, r *http.Request) {
	_, memberID, ok := s.employeeMemberID(w, r)
	if !ok {
		return
	}

	model := r.URL.Query().Get("model")
	if model == "" {
		model = "FINDRISC"
	}

	assessment, factors, err := s.store.LatestAssessment(r.Context(), memberID, model)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, r, http.StatusNotFound, "NO_RISK", "Оценка риска ещё не рассчитана", nil)
		return
	}
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить оценку", nil)
		return
	}

	writeJSON(w, http.StatusOK, toRiskDTO(assessment, factors))
}

func (s *Server) handleRiskHistory(w http.ResponseWriter, r *http.Request) {
	_, memberID, ok := s.employeeMemberID(w, r)
	if !ok {
		return
	}

	model := r.URL.Query().Get("model")
	if model == "" {
		model = "FINDRISC"
	}

	assessments, err := s.store.RiskHistory(r.Context(), memberID, model, 30)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить историю", nil)
		return
	}

	items := make([]riskDTO, 0, len(assessments))
	for _, assessment := range assessments {
		items = append(items, toRiskDTO(assessment, nil))
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

type recommendationDTO struct {
	ID               string  `json:"id"`
	RiskAssessmentID *string `json:"risk_assessment_id"`
	Code             string  `json:"code"`
	TitleRU          string  `json:"title_ru"`
	BodyRU           string  `json:"body_ru"`
	Priority         string  `json:"priority"`
	CreatedAt        string  `json:"created_at"`
}

func (s *Server) handleRecommendations(w http.ResponseWriter, r *http.Request) {
	_, memberID, ok := s.employeeMemberID(w, r)
	if !ok {
		return
	}

	recommendations, err := s.store.Recommendations(r.Context(), memberID)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить рекомендации", nil)
		return
	}

	items := make([]recommendationDTO, 0, len(recommendations))
	for _, item := range recommendations {
		items = append(items, recommendationDTO{
			ID:               item.ID,
			RiskAssessmentID: item.RiskAssessmentID,
			Code:             item.Code,
			TitleRU:          item.TitleRU,
			BodyRU:           item.BodyRU,
			Priority:         item.Priority,
			CreatedAt:        store.FormatTime(item.CreatedAt),
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func formatTimePtr(value *time.Time) *string {
	if value == nil {
		return nil
	}

	formatted := store.FormatTime(*value)

	return &formatted
}
