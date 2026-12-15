package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/wellora/wellora/services/api/internal/domain"
)

const riskColumns = `id::text, member_id::text, model, model_version, assessed_at, status,
	score, risk_level, data_completeness::float8, input_snapshot, created_at`

func scanRisk(row interface{ Scan(...any) error }) (domain.RiskAssessment, error) {
	var assessment domain.RiskAssessment
	err := row.Scan(
		&assessment.ID, &assessment.MemberID, &assessment.Model, &assessment.ModelVersion,
		&assessment.AssessedAt, &assessment.Status, &assessment.Score, &assessment.RiskLevel,
		&assessment.DataCompleteness, &assessment.InputSnapshot, &assessment.CreatedAt,
	)

	return assessment, err
}

func (s *Store) InsertAssessment(ctx context.Context, assessment domain.RiskAssessment, factors []domain.RiskFactor, recommendations []domain.Recommendation) (domain.RiskAssessment, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.RiskAssessment{}, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	snapshot := assessment.InputSnapshot
	if len(snapshot) == 0 {
		snapshot = json.RawMessage(`{}`)
	}

	err = tx.QueryRow(ctx,
		`INSERT INTO risk_assessments (member_id, model, model_version, assessed_at, status, score, risk_level, data_completeness, input_snapshot)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9::jsonb)
		 RETURNING id::text, created_at`,
		assessment.MemberID, assessment.Model, assessment.ModelVersion, assessment.AssessedAt,
		assessment.Status, assessment.Score, assessment.RiskLevel, assessment.DataCompleteness, string(snapshot),
	).Scan(&assessment.ID, &assessment.CreatedAt)
	if err != nil {
		return domain.RiskAssessment{}, err
	}

	for _, factor := range factors {
		value := factor.ValueJSON
		if len(value) == 0 {
			value = json.RawMessage(`null`)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO risk_factors (risk_assessment_id, factor_code, label_ru, value_json, points, modifiable, sort_order)
			 VALUES ($1,$2,$3,$4::jsonb,$5,$6,$7)`,
			assessment.ID, factor.Code, factor.LabelRU, string(value), factor.Points, factor.Modifiable, factor.SortOrder,
		); err != nil {
			return domain.RiskAssessment{}, err
		}
	}

	for _, item := range recommendations {
		if _, err := tx.Exec(ctx,
			`INSERT INTO recommendations (member_id, risk_assessment_id, code, title_ru, body_ru, priority)
			 VALUES ($1,$2,$3,$4,$5,$6)`,
			assessment.MemberID, assessment.ID, item.Code, item.TitleRU, item.BodyRU, item.Priority,
		); err != nil {
			return domain.RiskAssessment{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.RiskAssessment{}, err
	}

	return assessment, nil
}

func (s *Store) AssessmentFactors(ctx context.Context, assessmentID string) ([]domain.RiskFactor, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT factor_code, label_ru, value_json, points, modifiable, sort_order
		 FROM risk_factors WHERE risk_assessment_id = $1 ORDER BY sort_order`,
		assessmentID,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	factors := []domain.RiskFactor{}
	for rows.Next() {
		var factor domain.RiskFactor
		if err := rows.Scan(&factor.Code, &factor.LabelRU, &factor.ValueJSON, &factor.Points, &factor.Modifiable, &factor.SortOrder); err != nil {
			return nil, err
		}
		factors = append(factors, factor)
	}

	return factors, rows.Err()
}

func (s *Store) LatestAssessment(ctx context.Context, memberID, model string) (domain.RiskAssessment, []domain.RiskFactor, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+riskColumns+` FROM risk_assessments
		 WHERE member_id = $1 AND model = $2
		 ORDER BY assessed_at DESC, created_at DESC LIMIT 1`,
		memberID, model,
	)

	assessment, err := scanRisk(row)
	if err != nil {
		return domain.RiskAssessment{}, nil, mapNotFound(err)
	}

	factors, err := s.AssessmentFactors(ctx, assessment.ID)
	if err != nil {
		return domain.RiskAssessment{}, nil, err
	}

	return assessment, factors, nil
}

func (s *Store) RiskHistory(ctx context.Context, memberID, model string, limit int) ([]domain.RiskAssessment, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}

	rows, err := s.pool.Query(ctx,
		`SELECT `+riskColumns+` FROM risk_assessments
		 WHERE member_id = $1 AND model = $2
		 ORDER BY assessed_at DESC, created_at DESC LIMIT $3`,
		memberID, model, limit,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := []domain.RiskAssessment{}
	for rows.Next() {
		assessment, err := scanRisk(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, assessment)
	}

	return items, rows.Err()
}

func (s *Store) Recommendations(ctx context.Context, memberID string) ([]domain.Recommendation, error) {
	rows, err := s.pool.Query(ctx,
		`WITH latest AS (
		   SELECT id FROM risk_assessments WHERE member_id = $1 ORDER BY assessed_at DESC LIMIT 1
		 )
		 SELECT id::text, member_id::text, risk_assessment_id::text, code, title_ru, body_ru, priority, created_at
		 FROM recommendations
		 WHERE member_id = $1 AND (risk_assessment_id = (SELECT id FROM latest) OR risk_assessment_id IS NULL)
		 ORDER BY CASE priority WHEN 'HIGH' THEN 0 WHEN 'MEDIUM' THEN 1 ELSE 2 END, created_at DESC`,
		memberID,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := []domain.Recommendation{}
	for rows.Next() {
		var item domain.Recommendation
		if err := rows.Scan(&item.ID, &item.MemberID, &item.RiskAssessmentID, &item.Code, &item.TitleRU, &item.BodyRU, &item.Priority, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

type TrendAssessment struct {
	MemberID     string
	AssessedAt   time.Time
	RiskLevel    string
	Completeness float64
}

func (s *Store) ListTrendAssessments(ctx context.Context, organizationID string, until time.Time) ([]TrendAssessment, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT ra.member_id::text, ra.assessed_at, ra.risk_level, ra.data_completeness::float8
		 FROM risk_assessments ra
		 JOIN members m ON m.id = ra.member_id
		 WHERE m.organization_id = $1 AND m.member_type = 'EMPLOYEE'
		   AND ra.model = 'FINDRISC' AND ra.status = 'CALCULATED'
		   AND ra.assessed_at <= $2
		 ORDER BY ra.assessed_at, ra.created_at, ra.id`,
		organizationID, until,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := []TrendAssessment{}
	for rows.Next() {
		var item TrendAssessment
		if err := rows.Scan(&item.MemberID, &item.AssessedAt, &item.RiskLevel, &item.Completeness); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (s *Store) GetSurvey(ctx context.Context, surveyID string) (domain.Survey, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+surveyColumns+` FROM surveys WHERE id = $1`, surveyID)
	survey, err := scanSurvey(row)
	if err != nil {
		return domain.Survey{}, mapNotFound(err)
	}

	return survey, nil
}

type SurveyRef struct {
	SurveyID    string
	MemberID    string
	CompletedAt time.Time
	Assessed    bool
}

func (s *Store) ListCompletedSurveyRefs(ctx context.Context, organizationID string) ([]SurveyRef, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT s.id::text, s.member_id::text, s.completed_at, EXISTS (
		   SELECT 1 FROM risk_assessments a WHERE a.member_id = s.member_id
		     AND a.status <> 'FAILED' AND a.input_snapshot->>'survey_id' = s.id::text
		 )
		 FROM surveys s JOIN members m ON m.id = s.member_id
		 WHERE m.organization_id = $1 AND s.status = 'COMPLETED' AND s.completed_at IS NOT NULL
		 ORDER BY s.completed_at`,
		organizationID,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := []SurveyRef{}
	for rows.Next() {
		var item SurveyRef
		if err := rows.Scan(&item.SurveyID, &item.MemberID, &item.CompletedAt, &item.Assessed); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
