package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/wellora/wellora/services/api/internal/domain"
)

const surveyColumns = `id::text, member_id::text, survey_type, status,
	physical_activity_30_min_daily, vegetables_fruit_daily, hypertension_medication,
	previous_high_glucose, family_history_diabetes, smoking, completed_at, created_at, updated_at`

func scanSurvey(row interface{ Scan(...any) error }) (domain.Survey, error) {
	var survey domain.Survey
	err := row.Scan(
		&survey.ID, &survey.MemberID, &survey.SurveyType, &survey.Status,
		&survey.PhysicalActivity30Min, &survey.VegetablesFruitDaily, &survey.HypertensionMedication,
		&survey.PreviousHighGlucose, &survey.FamilyHistoryDiabetes, &survey.Smoking,
		&survey.CompletedAt, &survey.CreatedAt, &survey.UpdatedAt,
	)

	return survey, err
}

func (s *Store) LatestSurvey(ctx context.Context, memberID string) (domain.Survey, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+surveyColumns+` FROM surveys
		 WHERE member_id = $1
		 ORDER BY COALESCE(completed_at, updated_at) DESC, created_at DESC
		 LIMIT 1`,
		memberID,
	)

	survey, err := scanSurvey(row)
	if err != nil {
		return domain.Survey{}, mapNotFound(err)
	}

	return survey, nil
}

func (s *Store) LatestCompletedSurvey(ctx context.Context, memberID string, asOf time.Time) (domain.Survey, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+surveyColumns+` FROM surveys
		 WHERE member_id = $1 AND status = 'COMPLETED' AND completed_at <= $2
		 ORDER BY completed_at DESC, id DESC
		 LIMIT 1`,
		memberID, asOf,
	)

	survey, err := scanSurvey(row)
	if err != nil {
		return domain.Survey{}, mapNotFound(err)
	}

	return survey, nil
}

type SurveyFields struct {
	PhysicalActivity30Min  *bool
	VegetablesFruitDaily   *bool
	HypertensionMedication *bool
	PreviousHighGlucose    *bool
	FamilyHistoryDiabetes  *string
	Smoking                *bool
}

func (s *Store) beginSurveyTx(ctx context.Context, memberID string) (pgx.Tx, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `SELECT 1 FROM members WHERE id = $1 FOR UPDATE`, memberID); err != nil {
		_ = tx.Rollback(ctx)
		return nil, err
	}

	return tx, nil
}

const latestDraftID = `SELECT id FROM surveys WHERE member_id = $1 AND status = 'DRAFT'
	ORDER BY updated_at DESC LIMIT 1`

func (s *Store) UpsertDraft(ctx context.Context, memberID string, fields SurveyFields) (domain.Survey, error) {
	tx, err := s.beginSurveyTx(ctx, memberID)
	if err != nil {
		return domain.Survey{}, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	args := []any{memberID, fields.PhysicalActivity30Min, fields.VegetablesFruitDaily,
		fields.HypertensionMedication, fields.PreviousHighGlucose, fields.FamilyHistoryDiabetes, fields.Smoking}
	survey, err := scanSurvey(tx.QueryRow(ctx,
		`UPDATE surveys SET
		   physical_activity_30_min_daily = $2,
		   vegetables_fruit_daily = $3,
		   hypertension_medication = $4,
		   previous_high_glucose = $5,
		   family_history_diabetes = $6,
		   smoking = $7,
		   updated_at = statement_timestamp()
		 WHERE status = 'DRAFT' AND id = (`+latestDraftID+`)
		 RETURNING `+surveyColumns, args...))
	if mapNotFound(err) == ErrNotFound {
		survey, err = scanSurvey(tx.QueryRow(ctx,
			`INSERT INTO surveys (member_id, survey_type, status,
			   physical_activity_30_min_daily, vegetables_fruit_daily, hypertension_medication,
			   previous_high_glucose, family_history_diabetes, smoking, created_at, updated_at)
			 VALUES ($1, 'FINDRISC', 'DRAFT', $2, $3, $4, $5, $6, $7, statement_timestamp(), statement_timestamp())
			 RETURNING `+surveyColumns, args...))
	}
	if err != nil {
		return domain.Survey{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Survey{}, err
	}

	return survey, nil
}

func (s *Store) CompleteLatestDraft(ctx context.Context, memberID string) (domain.Survey, error) {
	tx, err := s.beginSurveyTx(ctx, memberID)
	if err != nil {
		return domain.Survey{}, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	survey, err := scanSurvey(tx.QueryRow(ctx,
		`UPDATE surveys SET status = 'COMPLETED', completed_at = statement_timestamp(), updated_at = statement_timestamp()
		 WHERE status = 'DRAFT' AND id = (`+latestDraftID+`)
		 RETURNING `+surveyColumns, memberID))
	if mapNotFound(err) == ErrNotFound {
		return domain.Survey{}, ErrNoDraft
	}
	if err != nil {
		return domain.Survey{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Survey{}, err
	}

	return survey, nil
}

type SurveyUpsert struct {
	ID                     string
	MemberID               string
	SurveyType             string
	Status                 string
	PhysicalActivity30Min  *bool
	VegetablesFruitDaily   *bool
	HypertensionMedication *bool
	PreviousHighGlucose    *bool
	FamilyHistoryDiabetes  *string
	Smoking                *bool
	CompletedAt            *string
	CreatedAt              string
	UpdatedAt              string
}

func (s *Store) UpsertSurveys(ctx context.Context, items []SurveyUpsert) (created, updated int, err error) {
	if len(items) == 0 {
		return 0, 0, nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	for _, item := range items {
		var inserted bool
		err = tx.QueryRow(ctx,
			`INSERT INTO surveys (id, member_id, survey_type, status,
			   physical_activity_30_min_daily, vegetables_fruit_daily, hypertension_medication,
			   previous_high_glucose, family_history_diabetes, smoking,
			   completed_at, created_at, updated_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
			 ON CONFLICT (id) DO UPDATE SET
			   status = EXCLUDED.status,
			   physical_activity_30_min_daily = EXCLUDED.physical_activity_30_min_daily,
			   vegetables_fruit_daily = EXCLUDED.vegetables_fruit_daily,
			   hypertension_medication = EXCLUDED.hypertension_medication,
			   previous_high_glucose = EXCLUDED.previous_high_glucose,
			   family_history_diabetes = EXCLUDED.family_history_diabetes,
			   smoking = EXCLUDED.smoking,
			   completed_at = EXCLUDED.completed_at,
			   updated_at = EXCLUDED.updated_at
			 RETURNING (xmax = 0)`,
			item.ID, item.MemberID, item.SurveyType, item.Status,
			item.PhysicalActivity30Min, item.VegetablesFruitDaily, item.HypertensionMedication,
			item.PreviousHighGlucose, item.FamilyHistoryDiabetes, item.Smoking,
			item.CompletedAt, item.CreatedAt, item.UpdatedAt,
		).Scan(&inserted)
		if err != nil {
			return 0, 0, err
		}
		if inserted {
			created++
		} else {
			updated++
		}
	}

	return created, updated, tx.Commit(ctx)
}
