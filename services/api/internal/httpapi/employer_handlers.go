package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/wellora/calccore"

	"github.com/wellora/wellora/services/api/internal/domain"
	"github.com/wellora/wellora/services/api/internal/store"
)

type metricDTO struct {
	Numerator              int     `json:"numerator"`
	Denominator            int     `json:"denominator"`
	Rate                   float64 `json:"rate"`
	DenominatorDescription string  `json:"denominator_description"`
}

type overviewDTO struct {
	Suppressed         bool       `json:"suppressed"`
	OrganizationName   string     `json:"organization_name"`
	TotalEmployees     int        `json:"total_employees"`
	TotalFamilyMembers *int       `json:"total_family_members"`
	CompletedSurveys   *metricDTO `json:"completed_surveys"`
	Wearable30d        *metricDTO `json:"wearable_30d"`
	RecentBP           *metricDTO `json:"recent_bp"`
	RecentGlucose      *metricDTO `json:"recent_glucose"`
	CalculatedFindrisc *metricDTO `json:"calculated_findrisc"`
	DataAsOf           string     `json:"data_as_of"`
}

const (
	coveredEmployees = "Все застрахованные сотрудники"
	calculatedRisk   = "Сотрудники с последней рассчитанной оценкой FINDRISC"
)

func rate(numerator, denominator int) float64 {
	if denominator == 0 {
		return 0
	}

	return float64(numerator) / float64(denominator)
}

func visibleMetric(numerator, denominator, minimum int, description string) *metricDTO {
	if calccore.OutcomeSuppressed(numerator, denominator, minimum) {
		return nil
	}

	return &metricDTO{
		Numerator:              numerator,
		Denominator:            denominator,
		Rate:                   rate(numerator, denominator),
		DenominatorDescription: description,
	}
}

func overviewPayload(overview store.Overview, organizationName string, minimum int) any {
	if suppression := calccore.EvaluateCohort(overview.Employees, minimum); suppression.Suppressed {
		return suppression
	}

	var familyMembers *int
	if !calccore.CountSuppressed(overview.FamilyMembers, minimum) {
		familyMembers = &overview.FamilyMembers
	}

	return overviewDTO{
		OrganizationName:   organizationName,
		TotalEmployees:     overview.Employees,
		TotalFamilyMembers: familyMembers,
		CompletedSurveys:   visibleMetric(overview.Surveyed, overview.Employees, minimum, coveredEmployees),
		Wearable30d:        visibleMetric(overview.Wearable30d, overview.Employees, minimum, coveredEmployees),
		RecentBP:           visibleMetric(overview.RecentBP, overview.Employees, minimum, coveredEmployees),
		RecentGlucose:      visibleMetric(overview.RecentGlucose, overview.Employees, minimum, coveredEmployees),
		CalculatedFindrisc: visibleMetric(overview.Calculated, overview.Employees, minimum, coveredEmployees),
		DataAsOf:           overview.AsOf.Format("2006-01-02"),
	}
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	identity, _ := identityFrom(r.Context())
	overview, err := s.store.Overview(r.Context(), identity.OrganizationID)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить обзор", nil)
		return
	}

	organization, err := s.store.GetOrganization(r.Context(), identity.OrganizationID)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить обзор", nil)
		return
	}

	writeJSON(w, http.StatusOK, overviewPayload(overview, organization.Name, s.cfg.MinCohortSize))
}

type riskLevelItemDTO struct {
	RiskLevel     string  `json:"risk_level"`
	RiskLevelText string  `json:"risk_level_text"`
	Numerator     int     `json:"numerator"`
	Rate          float64 `json:"rate"`
}

type distributionDTO struct {
	Suppressed             bool               `json:"suppressed"`
	Denominator            int                `json:"denominator"`
	DenominatorDescription string             `json:"denominator_description"`
	Items                  []riskLevelItemDTO `json:"items"`
	HighRisk               *metricDTO         `json:"high_risk"`
}

func (s *Server) handleRiskDistribution(w http.ResponseWriter, r *http.Request) {
	identity, _ := identityFrom(r.Context())
	query, ok := parseAssessmentQuery(w, r)
	if !ok {
		return
	}

	distribution, denominator, err := s.store.RiskDistribution(r.Context(), identity.OrganizationID, query)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось рассчитать распределение", nil)
		return
	}

	writeJSON(w, http.StatusOK, distributionPayload(distribution, denominator, s.cfg.MinCohortSize))
}

func distributionPayload(distribution map[string]int, denominator, minimum int) any {
	if suppression := calccore.EvaluateCohort(denominator, minimum); suppression.Suppressed {
		return suppression
	}

	highCount := distribution["HIGH"] + distribution["VERY_HIGH"]
	payload := distributionDTO{
		Denominator:            denominator,
		DenominatorDescription: calculatedRisk,
		HighRisk:               visibleMetric(highCount, denominator, minimum, calculatedRisk),
	}
	items := make([]riskLevelItemDTO, 0, len(calccore.RiskLevelCodes))
	for _, level := range calccore.RiskLevelCodes {
		count := distribution[level]
		if calccore.OutcomeSuppressed(count, denominator, minimum) {
			return payload
		}
		items = append(items, riskLevelItemDTO{
			RiskLevel:     level,
			RiskLevelText: calccore.RiskLevelLabel(level),
			Numerator:     count,
			Rate:          rate(count, denominator),
		})
	}

	payload.Items = items

	return payload
}

type factorItemDTO struct {
	Code       string   `json:"code"`
	LabelRU    string   `json:"label_ru"`
	Numerator  *int     `json:"numerator"`
	Rate       *float64 `json:"rate"`
	Suppressed bool     `json:"suppressed"`
}

type riskFactorsDTO struct {
	Suppressed             bool            `json:"suppressed"`
	Denominator            int             `json:"denominator"`
	DenominatorDescription string          `json:"denominator_description"`
	Items                  []factorItemDTO `json:"items"`
	Smoking                *metricDTO      `json:"smoking"`
}

var factorLabels = map[string]string{
	"PHYSICAL_ACTIVITY":       "Низкая физическая активность",
	"BMI":                     "ИМТ выше порога",
	"WAIST":                   "Большая окружность талии",
	"VEGETABLES_FRUIT":        "Нет ежедневного употребления овощей и фруктов",
	"HYPERTENSION_MEDICATION": "Приём препаратов от повышенного давления",
}

func (s *Server) handleRiskFactors(w http.ResponseWriter, r *http.Request) {
	identity, _ := identityFrom(r.Context())
	query, ok := parseAssessmentQuery(w, r)
	if !ok {
		return
	}

	stats, err := s.store.RiskFactors(r.Context(), identity.OrganizationID, query)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить факторы риска", nil)
		return
	}

	writeJSON(w, http.StatusOK, riskFactorsPayload(stats, s.cfg.MinCohortSize))
}

func riskFactorsPayload(stats store.RiskFactorStats, minimum int) any {
	if suppression := calccore.EvaluateCohort(stats.Denominator, minimum); suppression.Suppressed {
		return suppression
	}

	counts := map[string]int{}
	for _, factor := range stats.Factors {
		counts[factor.Code] += factor.Count
	}

	codes := []string{"PHYSICAL_ACTIVITY", "BMI", "WAIST", "VEGETABLES_FRUIT", "HYPERTENSION_MEDICATION"}
	items := make([]factorItemDTO, 0, len(codes))
	for _, code := range codes {
		count := counts[code]
		item := factorItemDTO{Code: code, LabelRU: factorLabels[code]}
		item.Suppressed = calccore.OutcomeSuppressed(count, stats.Denominator, minimum)
		if !item.Suppressed {
			value := rate(count, stats.Denominator)
			item.Numerator, item.Rate = &count, &value
		}
		items = append(items, item)
	}

	return riskFactorsDTO{
		Denominator:            stats.Denominator,
		DenominatorDescription: calculatedRisk,
		Items:                  items,
		Smoking:                visibleMetric(stats.Smoking, stats.Denominator, minimum, calculatedRisk),
	}
}

type cohortItemDTO struct {
	Department   string   `json:"department"`
	Denominator  int      `json:"denominator"`
	HighRisk     *int     `json:"high_risk"`
	HighRiskRate *float64 `json:"high_risk_rate"`
	Suppressed   bool     `json:"suppressed"`
}

type cohortsDTO struct {
	Suppressed bool              `json:"suppressed"`
	Filters    map[string]string `json:"filters"`
	Items      []cohortItemDTO   `json:"items"`
}

func (s *Server) handleCohorts(w http.ResponseWriter, r *http.Request) {
	identity, _ := identityFrom(r.Context())
	query, ok := parseAssessmentQuery(w, r)
	if !ok {
		return
	}

	rows, err := s.store.DepartmentCohorts(r.Context(), identity.OrganizationID, query)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить когорты", nil)
		return
	}

	writeJSON(w, http.StatusOK, cohortsPayload(rows, query, s.cfg.MinCohortSize))
}

func cohortsPayload(rows []store.CohortRow, query store.AssessmentQuery, minimum int) any {
	total := 0
	sizesWithheld, outcomesWithheld := false, false
	for _, row := range rows {
		total += row.Denominator
		sizesWithheld = sizesWithheld || row.Denominator < minimum
		outcomesWithheld = outcomesWithheld || calccore.OutcomeSuppressed(row.HighRisk, row.Denominator, minimum)
	}

	if suppression := calccore.EvaluateCohort(total, minimum); suppression.Suppressed {
		return suppression
	}

	payload := cohortsDTO{
		Filters: map[string]string{
			"department": query.Department,
			"age_group":  query.AgeGroup,
			"sex":        query.Sex,
		},
	}

	if sizesWithheld {
		return payload
	}

	payload.Items = make([]cohortItemDTO, 0, len(rows))
	for _, row := range rows {
		item := cohortItemDTO{Department: row.Department, Denominator: row.Denominator, Suppressed: outcomesWithheld}
		if !outcomesWithheld {
			high := row.HighRisk
			highRate := rate(high, row.Denominator)
			item.HighRisk, item.HighRiskRate = &high, &highRate
		}
		payload.Items = append(payload.Items, item)
	}

	return payload
}

type trendItemDTO struct {
	Month        string   `json:"month"`
	Denominator  *int     `json:"denominator"`
	HighRisk     *int     `json:"high_risk_numerator"`
	HighRiskRate *float64 `json:"high_risk_rate"`
	Completeness *float64 `json:"completeness"`
	Suppressed   bool     `json:"suppressed"`
}

type trendsDTO struct {
	From  string         `json:"from"`
	To    string         `json:"to"`
	Items []trendItemDTO `json:"items"`
}

func (s *Server) handleTrends(w http.ResponseWriter, r *http.Request) {
	identity, _ := identityFrom(r.Context())
	asOf, err := s.store.DataAsOf(r.Context(), identity.OrganizationID)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить динамику", nil)
		return
	}

	from, to, ok := parseTrendRange(w, r, asOf)
	if !ok {
		return
	}

	assessments, err := s.store.ListTrendAssessments(r.Context(), identity.OrganizationID, to)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить динамику", nil)
		return
	}

	writeJSON(w, http.StatusOK, trendsDTO{
		From:  from.Format("2006-01-02"),
		To:    to.Format("2006-01-02"),
		Items: trendItems(from, to, assessments, s.cfg.MinCohortSize),
	})
}

func parseTrendRange(w http.ResponseWriter, r *http.Request, asOf time.Time) (time.Time, time.Time, bool) {
	from, to, ok := parseDateRange(w, r, &asOf)
	if !ok {
		return time.Time{}, time.Time{}, false
	}
	if from == nil {
		months := 6
		if raw := r.URL.Query().Get("months"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 1 || parsed > 24 {
				writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Период должен быть от 1 до 24 месяцев", nil)
				return time.Time{}, time.Time{}, false
			}
			months = parsed
		}
		return firstOfMonth(*to).AddDate(0, -(months - 1), 0), *to, true
	}

	return firstOfMonth(*from), *to, true
}

func trendItems(from, to time.Time, assessments []store.TrendAssessment, minimum int) []trendItemDTO {
	items := []trendItemDTO{}
	latest := map[string]store.TrendAssessment{}
	next, high := 0, 0
	completeness := 0.0

	for month := from; !month.After(to); month = month.AddDate(0, 1, 0) {
		monthEnd := month.AddDate(0, 1, 0).Add(-time.Nanosecond)
		if monthEnd.After(to) {
			monthEnd = to
		}
		for next < len(assessments) && !assessments[next].AssessedAt.After(monthEnd) {
			assessment := assessments[next]
			previous := latest[assessment.MemberID]
			if previous.RiskLevel == "HIGH" || previous.RiskLevel == "VERY_HIGH" {
				high--
			}
			if assessment.RiskLevel == "HIGH" || assessment.RiskLevel == "VERY_HIGH" {
				high++
			}
			completeness += assessment.Completeness - previous.Completeness
			latest[assessment.MemberID] = assessment
			next++
		}
		items = append(items, trendItem(month, len(latest), high, completeness, minimum))
	}

	return items
}

func trendItem(month time.Time, denominator, high int, completenessSum float64, minimum int) trendItemDTO {
	label := month.Format("2006-01")
	if calccore.OutcomeSuppressed(high, denominator, minimum) {
		return trendItemDTO{Month: label, Suppressed: true}
	}

	highRate := rate(high, denominator)
	completeness := completenessSum / float64(denominator)

	return trendItemDTO{
		Month:        label,
		Denominator:  &denominator,
		HighRisk:     &high,
		HighRiskRate: &highRate,
		Completeness: &completeness,
	}
}

func firstOfMonth(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func parseDateRange(w http.ResponseWriter, r *http.Request, defaultTo *time.Time) (*time.Time, *time.Time, bool) {
	var from *time.Time
	to := defaultTo
	params := r.URL.Query()
	if value := params.Get("from"); value != "" {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректная дата from", nil)
			return nil, nil, false
		}
		from = &parsed
	}

	if value := params.Get("to"); value != "" {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректная дата to", nil)
			return nil, nil, false
		}
		end := parsed.Add(24*time.Hour - time.Nanosecond)
		to = &end
	}

	if from != nil && to != nil && from.After(*to) {
		writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Дата from не может быть позже даты to", nil)
		return nil, nil, false
	}

	return from, to, true
}

func parseAssessmentQuery(w http.ResponseWriter, r *http.Request) (store.AssessmentQuery, bool) {
	from, to, ok := parseDateRange(w, r, nil)
	if !ok {
		return store.AssessmentQuery{}, false
	}

	query := store.AssessmentQuery{
		Department: r.URL.Query().Get("department"),
		AgeGroup:   r.URL.Query().Get("age_group"),
		Sex:        r.URL.Query().Get("sex"),
		From:       from,
		To:         to,
	}

	switch query.AgeGroup {
	case "", "18_29", "30_39", "40_49", "50_59", "60_PLUS":
	default:
		writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректная возрастная группа", nil)
		return store.AssessmentQuery{}, false
	}

	return query, true
}

type programDTO struct {
	ID                           string `json:"id"`
	Name                         string `json:"name"`
	Description                  string `json:"description"`
	TargetRiskModel              string `json:"target_risk_model"`
	TargetMinLevel               string `json:"target_min_level"`
	DefaultCostPerParticipantRub string `json:"default_cost_per_participant_rub"`
	IsActive                     bool   `json:"is_active"`
}

func toProgramDTO(program domain.PreventionProgram) programDTO {
	return programDTO{
		ID:                           program.ID,
		Name:                         program.Name,
		Description:                  program.Description,
		TargetRiskModel:              program.TargetRiskModel,
		TargetMinLevel:               program.TargetMinLevel,
		DefaultCostPerParticipantRub: program.DefaultCostPerParticipantSt,
		IsActive:                     program.IsActive,
	}
}

func (s *Server) handlePrograms(w http.ResponseWriter, r *http.Request) {
	identity, _ := identityFrom(r.Context())
	programs, err := s.store.ListPrograms(r.Context(), identity.OrganizationID)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить программы", nil)
		return
	}

	items := make([]programDTO, 0, len(programs))
	for _, program := range programs {
		items = append(items, toProgramDTO(program))
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
