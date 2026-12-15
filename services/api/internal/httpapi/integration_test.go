package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wellora/wellora/services/api/internal/auth"
	"github.com/wellora/wellora/services/api/internal/config"
	"github.com/wellora/wellora/services/api/internal/migrator"
	"github.com/wellora/wellora/services/api/internal/risks"
	"github.com/wellora/wellora/services/api/internal/store"
)

type integrationEnv struct {
	t      *testing.T
	ctx    context.Context
	pool   *pgxpool.Pool
	server *httptest.Server
	client *http.Client
}

func newIntegrationEnv(t *testing.T) *integrationEnv {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run integration tests against disposable PostgreSQL")
	}
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") ||
		u.Hostname() != "127.0.0.1" || u.Port() == "" || u.Port() == "5432" || u.Path != "/survey_test" {
		t.Fatal("expected the disposable survey_test database on a loopback port")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)
	schema := fmt.Sprintf("http_%d", time.Now().UnixNano())
	migrationDSN := *u
	migrationDSN.RawQuery = url.Values{"sslmode": {"disable"}, "search_path": {schema}}.Encode()
	adminPool, err := pgxpool.New(ctx, migrationDSN.String())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adminPool.Exec(ctx, `CREATE SCHEMA `+schema); err != nil {
		adminPool.Close()
		t.Fatal(err)
	}
	if err := migrator.Up(migrationDSN.String()); err != nil {
		adminPool.Close()
		t.Fatal(err)
	}
	adminPool.Close()

	scoped := *u
	scoped.RawQuery = url.Values{
		"sslmode":          {"disable"},
		"search_path":      {schema},
		"application_name": {schema},
	}.Encode()
	pool, err := pgxpool.New(ctx, scoped.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	cfg := config.Config{
		BaseURL:         "http://localhost:8080",
		MinCohortSize:   10,
		DemoMode:        true,
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := store.New(pool)
	tokens := auth.NewManager("integration-test-secret", cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	server := httptest.NewServer(New(cfg, logger, repo, tokens, risks.New(repo)).Handler())
	t.Cleanup(server.Close)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}

	return &integrationEnv{
		t:      t,
		ctx:    ctx,
		pool:   pool,
		server: server,
		client: &http.Client{Jar: jar},
	}
}

func (e *integrationEnv) exec(query string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(e.ctx, query, args...); err != nil {
		e.t.Fatalf("exec %q: %v", query, err)
	}
}

func (e *integrationEnv) scalar(query string, args ...any) string {
	e.t.Helper()
	var value string
	if err := e.pool.QueryRow(e.ctx, query, args...).Scan(&value); err != nil {
		e.t.Fatalf("query %q: %v", query, err)
	}
	return value
}

func (e *integrationEnv) insertOrganization(name, slug string) string {
	return e.scalar(`INSERT INTO organizations (name, slug) VALUES ($1, $2) RETURNING id::text`, name, slug)
}

func (e *integrationEnv) insertMember(orgID, externalID, department, sex, birthDate string, height, weight, waist *float64) string {
	return e.scalar(
		`INSERT INTO members (organization_id, external_id, member_type, relation, department, sex, birth_date,
		   height_cm, weight_kg, waist_cm, coverage_started_at)
		 VALUES ($1,$2,'EMPLOYEE','SELF',$3,$4,$5::date,$6,$7,$8,'2025-01-01')
		 RETURNING id::text`,
		orgID, externalID, department, sex, birthDate, height, weight, waist,
	)
}

func (e *integrationEnv) insertUser(orgID string, memberID *string, email, password, role string) {
	e.t.Helper()
	hash, err := auth.HashPassword(password)
	if err != nil {
		e.t.Fatal(err)
	}
	e.exec(
		`INSERT INTO users (organization_id, member_id, email, password_hash, role)
		 VALUES ($1,$2,$3,$4,$5)`,
		orgID, memberID, email, hash, role,
	)
}

func (e *integrationEnv) insertAssessment(memberID, level string, score int, assessedAt time.Time) string {
	return e.scalar(
		`INSERT INTO risk_assessments (member_id, model, model_version, assessed_at, status, score, risk_level, data_completeness)
		 VALUES ($1,'FINDRISC','findrisc-v1',$2,'CALCULATED',$3,$4,1)
		 RETURNING id::text`,
		memberID, assessedAt, score, level,
	)
}

func (e *integrationEnv) request(method, path string, body any, out any) *http.Response {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			e.t.Fatal(err)
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(e.ctx, method, e.server.URL+path, reader)
	if err != nil {
		e.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		e.t.Fatal(err)
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			e.t.Fatalf("decode %s %s (%d): %v; body=%s", method, path, resp.StatusCode, err, raw)
		}
	}
	return resp
}

func (e *integrationEnv) expectStatus(resp *http.Response, want int) {
	e.t.Helper()
	if resp.StatusCode != want {
		e.t.Fatalf("%s %s returned %d, want %d", resp.Request.Method, resp.Request.URL.Path, resp.StatusCode, want)
	}
}

func (e *integrationEnv) login(email, password string) {
	e.t.Helper()
	var me map[string]any
	resp := e.request(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": email, "password": password,
	}, &me)
	e.expectStatus(resp, http.StatusOK)
}

func floatPtr(value float64) *float64 {
	return &value
}

func TestIntegrationEmployeeJourney(t *testing.T) {
	env := newIntegrationEnv(t)
	orgID := env.insertOrganization("Test Org", "test-org")
	birthDate := fmt.Sprintf("%d-01-01", time.Now().UTC().Year()-47)
	memberID := env.insertMember(orgID, "EMP-1", "ИТ", "MALE", birthDate, floatPtr(178), floatPtr(98.86), floatPtr(104))
	env.insertUser(orgID, &memberID, "employee@test.local", "secret123", "EMPLOYEE")

	var me struct {
		Role     string `json:"role"`
		MemberID string `json:"member_id"`
	}
	resp := env.request(http.MethodGet, "/api/v1/me", nil, &me)
	env.expectStatus(resp, http.StatusUnauthorized)

	resp = env.request(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": "employee@test.local", "password": "wrong",
	}, nil)
	env.expectStatus(resp, http.StatusUnauthorized)
	env.login("employee@test.local", "secret123")

	resp = env.request(http.MethodGet, "/api/v1/me", nil, &me)
	env.expectStatus(resp, http.StatusOK)
	if me.Role != "EMPLOYEE" || me.MemberID != memberID {
		t.Fatalf("unexpected me: %+v", me)
	}

	resp = env.request(http.MethodGet, "/api/v1/employer/overview", nil, nil)
	env.expectStatus(resp, http.StatusForbidden)

	var profile struct {
		HeightCm *float64 `json:"height_cm"`
		WeightKg *float64 `json:"weight_kg"`
	}
	resp = env.request(http.MethodGet, "/api/v1/employee/profile", nil, &profile)
	env.expectStatus(resp, http.StatusOK)
	if profile.HeightCm == nil || *profile.HeightCm != 178 {
		t.Fatalf("unexpected profile: %+v", profile)
	}

	var validation struct {
		Error struct {
			Code   string            `json:"code"`
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	resp = env.request(http.MethodPut, "/api/v1/employee/profile", map[string]any{"weight_kg": 10}, &validation)
	env.expectStatus(resp, http.StatusBadRequest)
	if validation.Error.Code != "VALIDATION_ERROR" || validation.Error.Fields["weight_kg"] == "" {
		t.Fatalf("unexpected validation error: %+v", validation)
	}

	resp = env.request(http.MethodPut, "/api/v1/employee/profile", map[string]any{
		"height_cm": 178.5, "weight_kg": 81.4, "waist_cm": 95,
	}, &profile)
	env.expectStatus(resp, http.StatusOK)
	if profile.HeightCm == nil || *profile.HeightCm != 178.5 || profile.WeightKg == nil || *profile.WeightKg != 81.4 {
		t.Fatalf("profile was not updated: %+v", profile)
	}

	var surveyResponse struct {
		Survey *struct {
			Status string `json:"status"`
		} `json:"survey"`
	}
	resp = env.request(http.MethodGet, "/api/v1/employee/survey", nil, &surveyResponse)
	env.expectStatus(resp, http.StatusOK)
	if surveyResponse.Survey != nil {
		t.Fatalf("expected no survey, got %+v", surveyResponse.Survey)
	}

	survey := map[string]any{
		"physical_activity_30_min_daily": true,
		"vegetables_fruit_daily":         true,
		"hypertension_medication":        false,
		"previous_high_glucose":          false,
		"family_history_diabetes":        "SECOND_DEGREE",
		"smoking":                        false,
	}
	resp = env.request(http.MethodPut, "/api/v1/employee/survey", survey, &surveyResponse)
	env.expectStatus(resp, http.StatusOK)
	if surveyResponse.Survey == nil || surveyResponse.Survey.Status != "DRAFT" {
		t.Fatalf("unexpected draft: %+v", surveyResponse.Survey)
	}
	resp = env.request(http.MethodPost, "/api/v1/employee/survey/complete", nil, &surveyResponse)
	env.expectStatus(resp, http.StatusOK)
	if surveyResponse.Survey == nil || surveyResponse.Survey.Status != "COMPLETED" {
		t.Fatalf("unexpected completed survey: %+v", surveyResponse.Survey)
	}
	resp = env.request(http.MethodPost, "/api/v1/employee/survey/complete", nil, &validation)
	env.expectStatus(resp, http.StatusConflict)
	if validation.Error.Code != "NO_DRAFT" {
		t.Fatalf("unexpected conflict code: %+v", validation)
	}

	var risk struct {
		ID        string `json:"id"`
		Model     string `json:"model"`
		Status    string `json:"status"`
		Score     *int   `json:"score"`
		RiskLevel string `json:"risk_level"`
		Factors   []struct {
			Code   string `json:"code"`
			Points int    `json:"points"`
		} `json:"factors"`
	}
	resp = env.request(http.MethodPost, "/api/v1/employee/risks/findrisc/calculate", nil, &risk)
	env.expectStatus(resp, http.StatusOK)
	if risk.Model != "FINDRISC" || risk.Status != "CALCULATED" || risk.Score == nil || *risk.Score != 9 || risk.RiskLevel != "SLIGHTLY_ELEVATED" {
		t.Fatalf("unexpected risk: %+v", risk)
	}
	foundFamily := false
	for _, factor := range risk.Factors {
		if factor.Code == "FAMILY_HISTORY" && factor.Points == 3 {
			foundFamily = true
		}
	}
	if !foundFamily {
		t.Fatalf("expected FAMILY_HISTORY=3 in factors: %+v", risk.Factors)
	}

	var latest struct {
		ID string `json:"id"`
	}
	resp = env.request(http.MethodGet, "/api/v1/employee/risks/latest?model=FINDRISC", nil, &latest)
	env.expectStatus(resp, http.StatusOK)
	if latest.ID != risk.ID {
		t.Fatalf("latest id = %s, want %s", latest.ID, risk.ID)
	}

	var history struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	resp = env.request(http.MethodGet, "/api/v1/employee/risks/history?model=FINDRISC", nil, &history)
	env.expectStatus(resp, http.StatusOK)
	if len(history.Items) != 1 || history.Items[0].ID != risk.ID {
		t.Fatalf("unexpected history: %+v", history.Items)
	}

	var recommendations struct {
		Items []struct {
			Code string `json:"code"`
		} `json:"items"`
	}
	resp = env.request(http.MethodGet, "/api/v1/employee/recommendations", nil, &recommendations)
	env.expectStatus(resp, http.StatusOK)
	if len(recommendations.Items) == 0 {
		t.Fatal("expected recommendations for elevated BMI/waist")
	}

	var syntheticData struct {
		ProfileUpdated  bool `json:"profile_updated"`
		SurveyCompleted bool `json:"survey_completed"`
		WearableDays    int  `json:"wearable_days"`
		Observations    int  `json:"observations"`
		Risk            struct {
			Status    string `json:"status"`
			Score     *int   `json:"score"`
			RiskLevel string `json:"risk_level"`
		} `json:"risk"`
	}
	resp = env.request(http.MethodPost, "/api/v1/employee/synthetic-data", nil, &syntheticData)
	env.expectStatus(resp, http.StatusOK)
	if !syntheticData.ProfileUpdated || !syntheticData.SurveyCompleted ||
		syntheticData.WearableDays != 90 || syntheticData.Observations == 0 ||
		syntheticData.Risk.Status != "CALCULATED" || syntheticData.Risk.Score == nil || syntheticData.Risk.RiskLevel == "" {
		t.Fatalf("unexpected synthetic employee data: %+v", syntheticData)
	}

	resp = env.request(http.MethodPost, "/api/v1/auth/logout", nil, nil)
	env.expectStatus(resp, http.StatusNoContent)
	resp = env.request(http.MethodGet, "/api/v1/me", nil, nil)
	env.expectStatus(resp, http.StatusUnauthorized)
}

func TestIntegrationEmployerAnalyticsAndSimulation(t *testing.T) {
	env := newIntegrationEnv(t)
	orgID := env.insertOrganization("Clinic Org", "clinic-org")
	env.insertUser(orgID, nil, "employer@test.local", "secret123", "EMPLOYER")
	env.insertUser(orgID, nil, "insurer@test.local", "secret123", "INSURER")

	assessedAt := time.Date(2026, 5, 15, 12, 0, 0, 0, time.UTC)
	earlier := time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)
	memberIDs := make([]string, 0, 45)
	for i := 0; i < 45; i++ {
		department := "ИТ"
		if i >= 40 {
			department = "Продажи"
		}
		memberIDs = append(memberIDs, env.insertMember(
			orgID, fmt.Sprintf("EMP-%03d", i+1), department, "FEMALE", "1990-01-01", nil, nil, nil,
		))
	}
	for i := 0; i < 40; i++ {
		level := "LOW"
		score := 3
		switch {
		case i >= 30:
			level, score = "HIGH", 17
		case i >= 20:
			level, score = "MODERATE", 13
		}
		env.insertAssessment(memberIDs[i], level, score, assessedAt)
		previous := "LOW"
		if i < 12 {
			previous = "HIGH"
		}
		env.insertAssessment(memberIDs[i], previous, score, earlier)
	}
	highAssessmentID := env.scalar(
		`SELECT id::text FROM risk_assessments WHERE member_id = $1 AND assessed_at = $2 ORDER BY created_at DESC LIMIT 1`,
		memberIDs[39], assessedAt,
	)
	env.exec(
		`INSERT INTO risk_factors (risk_assessment_id, factor_code, label_ru, points, modifiable, sort_order)
		 VALUES ($1,'BMI','ИМТ',3,true,1)`,
		highAssessmentID,
	)

	env.login("insurer@test.local", "secret123")
	resp := env.request(http.MethodGet, "/api/v1/employer/overview", nil, nil)
	env.expectStatus(resp, http.StatusForbidden)
	env.request(http.MethodPost, "/api/v1/auth/logout", nil, nil)

	env.login("employer@test.local", "secret123")

	var overview struct {
		Suppressed     bool `json:"suppressed"`
		TotalEmployees int  `json:"total_employees"`
		Calculated     *struct {
			Numerator   int     `json:"numerator"`
			Denominator int     `json:"denominator"`
			Rate        float64 `json:"rate"`
		} `json:"calculated_findrisc"`
		DataAsOf string `json:"data_as_of"`
	}
	resp = env.request(http.MethodGet, "/api/v1/employer/overview", nil, &overview)
	env.expectStatus(resp, http.StatusOK)
	if overview.Suppressed || overview.TotalEmployees != 45 || overview.Calculated != nil || overview.DataAsOf != "2026-05-15" {
		t.Fatalf("unexpected overview: %+v", overview)
	}

	var distribution struct {
		Suppressed  bool       `json:"suppressed"`
		Denominator int        `json:"denominator"`
		HighRisk    *metricDTO `json:"high_risk"`
		Items       []struct {
			RiskLevel string  `json:"risk_level"`
			Numerator int     `json:"numerator"`
			Rate      float64 `json:"rate"`
		} `json:"items"`
	}
	resp = env.request(http.MethodGet, "/api/v1/employer/risk-distribution", nil, &distribution)
	env.expectStatus(resp, http.StatusOK)
	if distribution.Suppressed || distribution.Denominator != 40 || distribution.HighRisk == nil || distribution.HighRisk.Numerator != 10 || distribution.HighRisk.Rate != 0.25 {
		t.Fatalf("unexpected distribution: %+v", distribution)
	}
	byLevel := map[string]int{}
	for _, item := range distribution.Items {
		byLevel[item.RiskLevel] = item.Numerator
	}
	if len(distribution.Items) != 5 || byLevel["LOW"] != 20 || byLevel["MODERATE"] != 10 || byLevel["HIGH"] != 10 || byLevel["VERY_HIGH"] != 0 {
		t.Fatalf("unexpected distribution levels: %+v", distribution.Items)
	}

	var suppressed struct {
		Suppressed bool   `json:"suppressed"`
		Bucket     string `json:"cohort_size_bucket"`
		Message    string `json:"message"`
	}
	resp = env.request(http.MethodGet, "/api/v1/employer/risk-distribution?department=Продажи", nil, &suppressed)
	env.expectStatus(resp, http.StatusOK)
	if !suppressed.Suppressed || suppressed.Bucket == "" || suppressed.Message == "" {
		t.Fatalf("expected suppressed response for small cohort, got %+v", suppressed)
	}

	var trends struct {
		From  string `json:"from"`
		To    string `json:"to"`
		Items []struct {
			Month        string   `json:"month"`
			Denominator  *int     `json:"denominator"`
			HighRiskRate *float64 `json:"high_risk_rate"`
			Suppressed   bool     `json:"suppressed"`
		} `json:"items"`
	}
	resp = env.request(http.MethodGet, "/api/v1/employer/trends?months=3", nil, &trends)
	env.expectStatus(resp, http.StatusOK)
	if trends.From != "2026-03-01" || trends.To != "2026-05-15" || len(trends.Items) != 3 {
		t.Fatalf("unexpected trends range: %+v", trends)
	}
	if trends.Items[0].Month != "2026-03" || trends.Items[0].HighRiskRate == nil || *trends.Items[0].HighRiskRate != 0.3 {
		t.Fatalf("unexpected first trend point: %+v", trends.Items[0])
	}
	if trends.Items[2].Month != "2026-05" || trends.Items[2].HighRiskRate == nil || *trends.Items[2].HighRiskRate != 0.25 || trends.Items[2].Denominator == nil || *trends.Items[2].Denominator != 40 {
		t.Fatalf("unexpected last trend point: %+v", trends.Items[2])
	}

	var validation struct {
		Error struct {
			Code   string            `json:"code"`
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	resp = env.request(http.MethodGet, "/api/v1/employer/trends?months=0", nil, &validation)
	env.expectStatus(resp, http.StatusBadRequest)

	var factors struct {
		Suppressed bool            `json:"suppressed"`
		Items      []factorItemDTO `json:"items"`
		Smoking    *metricDTO      `json:"smoking"`
	}
	resp = env.request(http.MethodGet, "/api/v1/employer/risk-factors", nil, &factors)
	env.expectStatus(resp, http.StatusOK)
	if factors.Suppressed || len(factors.Items) != 5 {
		t.Fatalf("unexpected factors: %+v", factors)
	}

	var simulation struct {
		Suppressed            bool    `json:"suppressed"`
		Total                 int     `json:"total"`
		BaselineHighRisk      float64 `json:"baseline_high_risk"`
		ProjectedHighRisk     float64 `json:"projected_high_risk"`
		ProjectedHighRiskRate float64 `json:"projected_high_risk_rate"`
		AbsoluteReductionRate float64 `json:"absolute_reduction_rate"`
		Affected              float64 `json:"affected"`
		DetailAvailable       bool    `json:"detail_available"`
		Assumptions           struct {
			CoverageRate          float64 `json:"coverage_rate"`
			RelativeRiskReduction float64 `json:"relative_risk_reduction"`
			HorizonMonths         int     `json:"horizon_months"`
		} `json:"assumptions"`
		Items []struct {
			Month  string `json:"month"`
			Levels []struct {
				RiskLevel string  `json:"risk_level"`
				Count     float64 `json:"count"`
			} `json:"levels"`
		} `json:"items"`
	}
	resp = env.request(http.MethodPost, "/api/v1/employer/scenarios/simulate", map[string]any{
		"coverage_rate": 0.7, "relative_risk_reduction": 0.25, "horizon_months": 12,
	}, &simulation)
	env.expectStatus(resp, http.StatusOK)
	if simulation.Suppressed || simulation.Total != 40 || simulation.BaselineHighRisk != 10 ||
		simulation.ProjectedHighRisk != 8.25 || simulation.ProjectedHighRiskRate != 0.2063 ||
		simulation.AbsoluteReductionRate != 0.0437 || simulation.Affected != 1.75 ||
		!simulation.DetailAvailable ||
		simulation.Assumptions.CoverageRate != 0.7 || simulation.Assumptions.HorizonMonths != 12 ||
		len(simulation.Items) != 13 || simulation.Items[0].Month != "2026-05" || simulation.Items[12].Month != "2027-05" {
		t.Fatalf("unexpected simulation: %+v", simulation)
	}
	var levelSum float64
	for _, level := range simulation.Items[12].Levels {
		levelSum += level.Count
		if level.RiskLevel == "MODERATE" && level.Count != 11.75 {
			t.Fatalf("projected moderate = %v, want 11.75", level.Count)
		}
	}
	if levelSum < 39.98 || levelSum > 40.02 {
		t.Fatalf("projected level sum = %v, want 40", levelSum)
	}

	for _, body := range []map[string]any{
		{"coverage_rate": 1.2, "relative_risk_reduction": 0.25, "horizon_months": 12},
		{"coverage_rate": 0.7, "relative_risk_reduction": 0.25},
		{"coverage_rate": 0.7, "relative_risk_reduction": 0.25, "horizon_months": 0},
	} {
		resp = env.request(http.MethodPost, "/api/v1/employer/scenarios/simulate", body, &validation)
		env.expectStatus(resp, http.StatusBadRequest)
		if validation.Error.Code != "VALIDATION_ERROR" {
			t.Fatalf("unexpected validation error: %+v", validation)
		}
	}
}

func TestIntegrationEmployerSimulationFallbackWhenLevelsWithheld(t *testing.T) {
	env := newIntegrationEnv(t)
	orgID := env.insertOrganization("Fallback Org", "fallback-org")
	env.insertUser(orgID, nil, "employer@fallback.local", "secret123", "EMPLOYER")

	assessedAt := time.Date(2026, 6, 10, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 20; i++ {
		memberID := env.insertMember(orgID, fmt.Sprintf("EMP-%03d", i+1), "ИТ", "FEMALE", "1990-01-01", nil, nil, nil)
		level, score := "LOW", 3
		if i >= 13 {
			level, score = "HIGH", 17
		} else if i >= 10 {
			level, score = "VERY_HIGH", 23
		}
		env.insertAssessment(memberID, level, score, assessedAt)
	}

	env.login("employer@fallback.local", "secret123")

	var distribution struct {
		Suppressed  bool              `json:"suppressed"`
		Denominator int               `json:"denominator"`
		Items       []json.RawMessage `json:"items"`
		HighRisk    *metricDTO        `json:"high_risk"`
	}
	resp := env.request(http.MethodGet, "/api/v1/employer/risk-distribution", nil, &distribution)
	env.expectStatus(resp, http.StatusOK)
	if distribution.Suppressed || distribution.Denominator != 20 || distribution.Items != nil ||
		distribution.HighRisk == nil || distribution.HighRisk.Numerator != 10 {
		t.Fatalf("unexpected distribution: %+v", distribution)
	}

	var simulation struct {
		Suppressed            bool    `json:"suppressed"`
		Total                 int     `json:"total"`
		BaselineHighRisk      float64 `json:"baseline_high_risk"`
		ProjectedHighRisk     float64 `json:"projected_high_risk"`
		ProjectedHighRiskRate float64 `json:"projected_high_risk_rate"`
		DetailAvailable       bool    `json:"detail_available"`
		Items                 []struct {
			Month  string            `json:"month"`
			Levels []json.RawMessage `json:"levels"`
		} `json:"items"`
	}
	resp = env.request(http.MethodPost, "/api/v1/employer/scenarios/simulate", map[string]any{
		"coverage_rate": 0.7, "relative_risk_reduction": 0.25, "horizon_months": 12,
	}, &simulation)
	env.expectStatus(resp, http.StatusOK)
	if simulation.Suppressed || simulation.Total != 20 || simulation.BaselineHighRisk != 10 ||
		simulation.ProjectedHighRisk != 8.25 || simulation.ProjectedHighRiskRate != 0.4125 ||
		simulation.DetailAvailable || len(simulation.Items) != 13 ||
		simulation.Items[0].Month != "2026-06" || len(simulation.Items[0].Levels) != 0 {
		t.Fatalf("unexpected fallback simulation: %+v", simulation)
	}
}

func TestIntegrationSyntheticDataGeneration(t *testing.T) {
	env := newIntegrationEnv(t)
	orgID := env.insertOrganization("Synthetic Org", "synthetic-org")
	env.insertUser(orgID, nil, "employer@synth.local", "secret123", "EMPLOYER")
	env.insertUser(orgID, nil, "insurer@synth.local", "secret123", "INSURER")
	env.scalar(
		`INSERT INTO prevention_programs (organization_id, name, description, target_risk_model, target_min_level, default_cost_per_participant_rub)
		 VALUES ($1, 'Диабет', 'Программа', 'FINDRISC', 'MODERATE', 12000)
		 RETURNING id::text`,
		orgID,
	)

	env.login("employer@synth.local", "secret123")

	var generated struct {
		EmployeesCreated      int `json:"employees_created"`
		SurveysCreated        int `json:"surveys_created"`
		AssessmentsCalculated int `json:"assessments_calculated"`
		WearableDays          int `json:"wearable_days"`
		Observations          int `json:"observations"`
	}
	resp := env.request(http.MethodPost, "/api/v1/employer/synthetic-data", map[string]any{"employees": 12}, &generated)
	env.expectStatus(resp, http.StatusOK)
	if generated.EmployeesCreated != 12 || generated.SurveysCreated != 12 ||
		generated.AssessmentsCalculated != 12 || generated.WearableDays != 12*14 || generated.Observations <= 0 {
		t.Fatalf("unexpected synthetic employer data: %+v", generated)
	}

	var overview struct {
		TotalEmployees int `json:"total_employees"`
		Calculated     *struct {
			Numerator   int     `json:"numerator"`
			Denominator int     `json:"denominator"`
			Rate        float64 `json:"rate"`
		} `json:"calculated_findrisc"`
	}
	resp = env.request(http.MethodGet, "/api/v1/employer/overview", nil, &overview)
	env.expectStatus(resp, http.StatusOK)
	if overview.TotalEmployees != 12 || overview.Calculated == nil ||
		overview.Calculated.Numerator != 12 || overview.Calculated.Denominator != 12 || overview.Calculated.Rate != 1 {
		t.Fatalf("unexpected overview after synthetic generation: %+v", overview)
	}

	var trends struct {
		Items []struct {
			Month string `json:"month"`
		} `json:"items"`
	}
	resp = env.request(http.MethodGet, "/api/v1/employer/trends?months=6", nil, &trends)
	env.expectStatus(resp, http.StatusOK)
	if len(trends.Items) != 6 {
		t.Fatalf("got %d trend points, want 6", len(trends.Items))
	}

	var validation struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	for _, count := range []int{0, 101} {
		resp = env.request(http.MethodPost, "/api/v1/employer/synthetic-data", map[string]any{"employees": count}, &validation)
		env.expectStatus(resp, http.StatusBadRequest)
		if validation.Error.Code != "VALIDATION_ERROR" {
			t.Fatalf("unexpected validation error: %+v", validation)
		}
	}

	resp = env.request(http.MethodPost, "/api/v1/auth/logout", nil, nil)
	env.expectStatus(resp, http.StatusNoContent)

	env.login("insurer@synth.local", "secret123")
	var scenarios struct {
		ScenariosCreated int `json:"scenarios_created"`
	}
	resp = env.request(http.MethodPost, "/api/v1/insurer/synthetic-data", map[string]any{"scenarios": 3}, &scenarios)
	env.expectStatus(resp, http.StatusOK)
	if scenarios.ScenariosCreated != 3 {
		t.Fatalf("scenarios created = %d, want 3", scenarios.ScenariosCreated)
	}

	var list struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	resp = env.request(http.MethodGet, "/api/v1/insurer/cost-scenarios", nil, &list)
	env.expectStatus(resp, http.StatusOK)
	if len(list.Items) != 3 {
		t.Fatalf("scenario list length = %d, want 3", len(list.Items))
	}
}

func TestIntegrationInsurerScenariosAndIsolation(t *testing.T) {
	env := newIntegrationEnv(t)
	orgA := env.insertOrganization("Insurer A", "insurer-a")
	orgB := env.insertOrganization("Insurer B", "insurer-b")
	env.insertUser(orgA, nil, "insurer-a@test.local", "secret123", "INSURER")
	env.insertUser(orgB, nil, "insurer-b@test.local", "secret123", "INSURER")
	programID := env.scalar(
		`INSERT INTO prevention_programs (organization_id, name, description, target_risk_model, target_min_level, default_cost_per_participant_rub)
		 VALUES ($1, 'Диабет', 'Программа', 'FINDRISC', 'MODERATE', 15000)
		 RETURNING id::text`,
		orgA,
	)

	env.login("insurer-a@test.local", "secret123")
	scenarioInput := map[string]any{
		"program_id":               programID,
		"target_population":        100,
		"participation_rate":       0.7,
		"event_probability":        0.12,
		"relative_risk_reduction":  0.2,
		"average_claim_cost_rub":   150000,
		"cost_per_participant_rub": 5000,
	}
	var result struct {
		NetFinancialEffect string  `json:"net_financial_effect_rub"`
		ROI                *string `json:"roi"`
		Assumptions        struct {
			ProgramID             *string `json:"program_id"`
			ParticipationRate     string  `json:"participation_rate"`
			CostPerParticipantRub string  `json:"cost_per_participant_rub"`
		} `json:"assumptions"`
	}
	resp := env.request(http.MethodPost, "/api/v1/insurer/cost-scenarios/calculate", scenarioInput, &result)
	env.expectStatus(resp, http.StatusOK)
	if result.NetFinancialEffect != "-98000.00" || result.ROI == nil || *result.ROI != "-0.2800" ||
		result.Assumptions.ProgramID == nil || *result.Assumptions.ProgramID != programID ||
		result.Assumptions.ParticipationRate != "0.7" || result.Assumptions.CostPerParticipantRub != "5000.00" {
		t.Fatalf("unexpected scenario result: %+v", result)
	}

	var validation struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	resp = env.request(http.MethodPost, "/api/v1/insurer/cost-scenarios/calculate", map[string]any{
		"target_population": 100,
	}, &validation)
	env.expectStatus(resp, http.StatusBadRequest)
	if validation.Error.Code != "VALIDATION_ERROR" {
		t.Fatalf("unexpected validation error: %+v", validation)
	}

	var saved struct {
		ID        string `json:"id"`
		CreatedAt string `json:"created_at"`
	}
	resp = env.request(http.MethodPost, "/api/v1/insurer/cost-scenarios", scenarioInput, &saved)
	env.expectStatus(resp, http.StatusCreated)
	if saved.ID == "" || saved.CreatedAt == "" {
		t.Fatalf("unexpected saved scenario: %+v", saved)
	}

	var list struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	resp = env.request(http.MethodGet, "/api/v1/insurer/cost-scenarios", nil, &list)
	env.expectStatus(resp, http.StatusOK)
	if len(list.Items) != 1 || list.Items[0].ID != saved.ID {
		t.Fatalf("unexpected scenario list: %+v", list.Items)
	}

	var fetched struct {
		ID string `json:"id"`
	}
	resp = env.request(http.MethodGet, "/api/v1/insurer/cost-scenarios/"+saved.ID, nil, &fetched)
	env.expectStatus(resp, http.StatusOK)
	if fetched.ID != saved.ID {
		t.Fatalf("fetched id = %s, want %s", fetched.ID, saved.ID)
	}

	resp = env.request(http.MethodPost, "/api/v1/auth/logout", nil, nil)
	env.expectStatus(resp, http.StatusNoContent)

	env.login("insurer-b@test.local", "secret123")
	resp = env.request(http.MethodGet, "/api/v1/insurer/cost-scenarios/"+saved.ID, nil, &validation)
	env.expectStatus(resp, http.StatusNotFound)
	if validation.Error.Code != "NOT_FOUND" {
		t.Fatalf("unexpected foreign scenario error: %+v", validation)
	}
	resp = env.request(http.MethodPost, "/api/v1/insurer/cost-scenarios/calculate", scenarioInput, &validation)
	env.expectStatus(resp, http.StatusBadRequest)
	if validation.Error.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected invalid program error, got %+v", validation)
	}
}
