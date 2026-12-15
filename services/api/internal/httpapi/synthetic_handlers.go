package httpapi

import (
	"encoding/json"
	"fmt"
	"math"
	mathrand "math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/wellora/calccore"

	"github.com/wellora/wellora/services/api/internal/store"
	"github.com/wellora/wellora/services/api/internal/synthetic"
)

const (
	maxSyntheticEmployees = 100
	maxSyntheticScenarios = 10
)

func (s *Server) requireDemo(w http.ResponseWriter, r *http.Request) bool {
	if !s.cfg.DemoMode {
		writeError(w, r, http.StatusForbidden, "DEMO_DISABLED", "Демо-режим отключён", nil)
		return false
	}
	return true
}

func boolPointer(value bool) *bool {
	return &value
}

func stringPointer(value string) *string {
	return &value
}

func floatPointer(value float64) *float64 {
	return &value
}

type syntheticEmployeeResponse struct {
	ProfileUpdated  bool    `json:"profile_updated"`
	SurveyCompleted bool    `json:"survey_completed"`
	WearableDays    int     `json:"wearable_days"`
	Observations    int     `json:"observations"`
	Risk            riskDTO `json:"risk"`
}

func (s *Server) handleGenerateEmployeeData(w http.ResponseWriter, r *http.Request) {
	if !s.requireDemo(w, r) {
		return
	}
	organizationID, memberID, ok := s.employeeMemberID(w, r)
	if !ok {
		return
	}

	member, err := s.store.GetMember(r.Context(), organizationID, memberID)
	if err != nil {
		writeError(w, r, http.StatusNotFound, "NOT_FOUND", "Профиль не найден", nil)
		return
	}

	now := time.Now().UTC()
	rng := mathrand.New(mathrand.NewSource(now.UnixNano()))
	age := calccore.AgeAt(member.BirthDate, now)
	data := synthetic.Generate(member.Sex, age, 90, rng, now)

	if _, err := s.store.UpdateMemberMeasurements(
		r.Context(), organizationID, memberID,
		floatPointer(data.HeightCm), floatPointer(data.WeightKg), floatPointer(data.WaistCm),
	); err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось обновить профиль", nil)
		return
	}

	observations := make([]store.ObservationUpsert, 0, len(data.Observations))
	for _, item := range data.Observations {
		observations = append(observations, store.ObservationUpsert{
			ID: synthetic.NewID(), MemberID: memberID, Type: item.Type, Value: item.Value,
			Unit: item.Unit, ObservedAt: item.ObservedAt.Format(time.RFC3339), Source: item.Source,
			CreatedAt: now.Format(time.RFC3339),
		})
	}
	if _, _, err := s.store.UpsertObservations(r.Context(), observations); err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось сохранить наблюдения", nil)
		return
	}

	wearables := make([]store.WearableUpsert, 0, len(data.Wearables))
	for _, item := range data.Wearables {
		sleep, heart, active := item.SleepMinutes, item.RestingHeartRate, item.ActiveMinutes
		wearables = append(wearables, store.WearableUpsert{
			ID: synthetic.NewID(), MemberID: memberID, Date: item.Date, Steps: item.Steps,
			SleepMinutes: &sleep, RestingHeartRate: &heart,
			ActiveMinutes: &active, Source: "SYNTHETIC_WEARABLE",
			CreatedAt: now.Format(time.RFC3339),
		})
	}
	if _, _, err := s.store.UpsertWearables(r.Context(), wearables); err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось сохранить активность", nil)
		return
	}

	fields := store.SurveyFields{
		PhysicalActivity30Min:  boolPointer(data.Survey.PhysicalActivity30Min),
		VegetablesFruitDaily:   boolPointer(data.Survey.VegetablesFruitDaily),
		HypertensionMedication: boolPointer(data.Survey.HypertensionMedication),
		PreviousHighGlucose:    boolPointer(data.Survey.PreviousHighGlucose),
		FamilyHistoryDiabetes:  stringPointer(data.Survey.FamilyHistoryDiabetes),
		Smoking:                boolPointer(data.Survey.Smoking),
	}
	if _, err := s.store.UpsertDraft(r.Context(), memberID, fields); err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось сохранить анкету", nil)
		return
	}
	if _, err := s.store.CompleteLatestDraft(r.Context(), memberID); err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось завершить анкету", nil)
		return
	}

	result, err := s.risks.CalculateLatest(r.Context(), organizationID, memberID, time.Now().UTC())
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось рассчитать риск", nil)
		return
	}

	s.store.RecordAudit(r.Context(), store.Audit{
		OrganizationID: &organizationID,
		EventType:      "synthetic_employee_data_generated",
		Metadata:       map[string]any{"member_id": memberID},
	})

	writeJSON(w, http.StatusOK, syntheticEmployeeResponse{
		ProfileUpdated:  true,
		SurveyCompleted: true,
		WearableDays:    len(wearables),
		Observations:    len(observations),
		Risk:            toRiskDTO(result.Assessment, result.Factors),
	})
}

type syntheticEmployerRequest struct {
	Employees int `json:"employees"`
}

type syntheticEmployerResponse struct {
	EmployeesCreated      int `json:"employees_created"`
	SurveysCreated        int `json:"surveys_created"`
	AssessmentsCalculated int `json:"assessments_calculated"`
	WearableDays          int `json:"wearable_days"`
	Observations          int `json:"observations"`
}

func (s *Server) handleGenerateEmployerData(w http.ResponseWriter, r *http.Request) {
	if !s.requireDemo(w, r) {
		return
	}
	identity, _ := identityFrom(r.Context())

	var request syntheticEmployerRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	if request.Employees < 1 || request.Employees > maxSyntheticEmployees {
		writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			fmt.Sprintf("Число сотрудников должно быть от 1 до %d", maxSyntheticEmployees), nil)
		return
	}

	departments, err := s.store.ListDepartments(r.Context(), identity.OrganizationID)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить подразделения", nil)
		return
	}
	if len(departments) == 0 {
		departments = synthetic.DefaultDepartments
	}

	now := time.Now().UTC()
	rng := mathrand.New(mathrand.NewSource(now.UnixNano()))
	prefix := strconv.FormatInt(now.UnixNano(), 36)

	members := make([]store.MemberUpsert, 0, request.Employees)
	surveys := make([]store.SurveyUpsert, 0, request.Employees)
	wearables := make([]store.WearableUpsert, 0, request.Employees*14)
	observations := make([]store.ObservationUpsert, 0, request.Employees*4)
	type pendingAssessment struct {
		memberID   string
		surveyID   string
		assessedAt time.Time
	}
	pending := make([]pendingAssessment, 0, request.Employees)

	for index := 0; index < request.Employees; index++ {
		sex := "FEMALE"
		if rng.Float64() < 0.52 {
			sex = "MALE"
		}
		age := 23 + rng.Intn(44)
		data := synthetic.Generate(sex, age, 14, rng, now)
		memberID := synthetic.NewID()
		surveyID := synthetic.NewID()
		department := departments[rng.Intn(len(departments))]
		birthDate := synthetic.BirthDateForAge(age, now, rng)
		daysAgo := 1 + (index*150)/request.Employees + rng.Intn(4)
		if daysAgo > 180 {
			daysAgo = 180
		}
		assessedAt := now.AddDate(0, 0, -daysAgo)
		externalID := fmt.Sprintf("SYN-%s-%03d", prefix, index+1)

		members = append(members, store.MemberUpsert{
			ID: memberID, OrganizationID: identity.OrganizationID, ExternalID: externalID,
			MemberType: "EMPLOYEE", Relation: "SELF", Department: stringPointer(department),
			Sex: sex, BirthDate: birthDate,
			HeightCm: floatPointer(data.HeightCm), WeightKg: floatPointer(data.WeightKg),
			WaistCm:       floatPointer(data.WaistCm),
			CoverageStart: now.AddDate(-2, 0, 0).Format("2006-01-02"),
			CreatedAt:     now.Format(time.RFC3339),
		})
		completedAt := assessedAt.Format(time.RFC3339)
		surveys = append(surveys, store.SurveyUpsert{
			ID: surveyID, MemberID: memberID, SurveyType: "FINDRISC", Status: "COMPLETED",
			PhysicalActivity30Min:  boolPointer(data.Survey.PhysicalActivity30Min),
			VegetablesFruitDaily:   boolPointer(data.Survey.VegetablesFruitDaily),
			HypertensionMedication: boolPointer(data.Survey.HypertensionMedication),
			PreviousHighGlucose:    boolPointer(data.Survey.PreviousHighGlucose),
			FamilyHistoryDiabetes:  stringPointer(data.Survey.FamilyHistoryDiabetes),
			Smoking:                boolPointer(data.Survey.Smoking),
			CompletedAt:            &completedAt, CreatedAt: completedAt, UpdatedAt: completedAt,
		})
		for _, item := range data.Wearables {
			sleep, heart, active := item.SleepMinutes, item.RestingHeartRate, item.ActiveMinutes
			wearables = append(wearables, store.WearableUpsert{
				ID: synthetic.NewID(), MemberID: memberID, Date: item.Date, Steps: item.Steps,
				SleepMinutes: &sleep, RestingHeartRate: &heart, ActiveMinutes: &active,
				Source: "SYNTHETIC_WEARABLE", CreatedAt: now.Format(time.RFC3339),
			})
		}
		for _, item := range data.Observations {
			observations = append(observations, store.ObservationUpsert{
				ID: synthetic.NewID(), MemberID: memberID, Type: item.Type, Value: item.Value,
				Unit: item.Unit, ObservedAt: item.ObservedAt.Format(time.RFC3339), Source: item.Source,
				CreatedAt: now.Format(time.RFC3339),
			})
		}
		pending = append(pending, pendingAssessment{memberID: memberID, surveyID: surveyID, assessedAt: assessedAt})
	}

	if _, _, err := s.store.UpsertMembers(r.Context(), members); err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось создать сотрудников", nil)
		return
	}
	if _, _, err := s.store.UpsertSurveys(r.Context(), surveys); err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось создать анкеты", nil)
		return
	}
	if _, _, err := s.store.UpsertWearables(r.Context(), wearables); err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось создать данные активности", nil)
		return
	}
	if _, _, err := s.store.UpsertObservations(r.Context(), observations); err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось создать наблюдения", nil)
		return
	}

	calculated := 0
	for _, item := range pending {
		result, err := s.risks.CalculateSurvey(r.Context(), identity.OrganizationID, item.memberID, item.surveyID, item.assessedAt)
		if err != nil {
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось рассчитать оценки риска", nil)
			return
		}
		if result.Assessment.Status == "CALCULATED" {
			calculated++
		}
	}

	s.store.RecordAudit(r.Context(), store.Audit{
		OrganizationID: &identity.OrganizationID,
		UserID:         &identity.UserID,
		EventType:      "synthetic_employees_generated",
		Metadata:       map[string]any{"employees": request.Employees},
	})

	writeJSON(w, http.StatusOK, syntheticEmployerResponse{
		EmployeesCreated:      len(members),
		SurveysCreated:        len(surveys),
		AssessmentsCalculated: calculated,
		WearableDays:          len(wearables),
		Observations:          len(observations),
	})
}

type syntheticInsurerRequest struct {
	Scenarios int `json:"scenarios"`
}

type syntheticInsurerResponse struct {
	ScenariosCreated int `json:"scenarios_created"`
}

func (s *Server) handleGenerateInsurerData(w http.ResponseWriter, r *http.Request) {
	if !s.requireDemo(w, r) {
		return
	}
	identity, _ := identityFrom(r.Context())

	var request syntheticInsurerRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	if request.Scenarios < 1 || request.Scenarios > maxSyntheticScenarios {
		writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			fmt.Sprintf("Число сценариев должно быть от 1 до %d", maxSyntheticScenarios), nil)
		return
	}

	programs, err := s.store.ListPrograms(r.Context(), identity.OrganizationID)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить программы", nil)
		return
	}

	now := time.Now().UTC()
	rng := mathrand.New(mathrand.NewSource(now.UnixNano()))
	created := 0
	for index := 0; index < request.Scenarios; index++ {
		var programID *string
		costPerParticipant := float64(5000 + rng.Intn(16)*1000)
		if len(programs) > 0 && rng.Float64() < 0.7 {
			program := programs[rng.Intn(len(programs))]
			id := program.ID
			programID = &id
			costPerParticipant = program.DefaultCostPerParticipant
		}
		request := scenarioRequest{
			ProgramID:             programID,
			TargetPopulation:      200 + rng.Intn(1800),
			ParticipationRate:     json.Number(strconv.FormatFloat(0.35+rng.Float64()*0.5, 'f', 4, 64)),
			EventProbability:      json.Number(strconv.FormatFloat(0.05+rng.Float64()*0.15, 'f', 4, 64)),
			RelativeRiskReduction: json.Number(strconv.FormatFloat(0.10+rng.Float64()*0.35, 'f', 4, 64)),
			AverageClaimCostRub:   json.Number(strconv.FormatFloat(math.Round(float64(50000+rng.Intn(41)*5000)), 'f', 2, 64)),
			CostPerParticipantRub: json.Number(strconv.FormatFloat(math.Round(costPerParticipant*100)/100, 'f', 2, 64)),
		}
		input, response, err := request.calculate()
		if err != nil {
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось рассчитать сценарий", nil)
			return
		}
		payload, err := json.Marshal(response)
		if err != nil {
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось сохранить сценарий", nil)
			return
		}
		if _, _, err := s.store.CreateCostScenario(
			r.Context(), identity.OrganizationID, identity.UserID,
			response.Assumptions.ProgramID, input, payload,
		); err != nil {
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось сохранить сценарий", nil)
			return
		}
		created++
	}

	s.store.RecordAudit(r.Context(), store.Audit{
		OrganizationID: &identity.OrganizationID,
		UserID:         &identity.UserID,
		EventType:      "synthetic_cost_scenarios_generated",
		Metadata:       map[string]any{"scenarios": created},
	})

	writeJSON(w, http.StatusOK, syntheticInsurerResponse{ScenariosCreated: created})
}
