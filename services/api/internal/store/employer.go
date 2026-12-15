package store

import (
	"context"
	"fmt"
	"time"

	"github.com/wellora/wellora/services/api/internal/domain"
)

type AssessmentQuery struct {
	Department string
	AgeGroup   string
	Sex        string
	From       *time.Time
	To         *time.Time
}

func (q AssessmentQuery) apply(args []any, conditions []string) ([]any, []string) {
	if q.Department != "" {
		args = append(args, q.Department)
		conditions = append(conditions, fmt.Sprintf("m.department = $%d", len(args)))
	}
	if q.Sex != "" {
		args = append(args, q.Sex)
		conditions = append(conditions, fmt.Sprintf("m.sex = $%d", len(args)))
	}
	if q.AgeGroup != "" {
		switch q.AgeGroup {
		case "18_29":
			conditions = append(conditions, "m.birth_date <= CURRENT_DATE - INTERVAL '18 years' AND m.birth_date > CURRENT_DATE - INTERVAL '30 years'")
		case "30_39":
			conditions = append(conditions, "m.birth_date <= CURRENT_DATE - INTERVAL '30 years' AND m.birth_date > CURRENT_DATE - INTERVAL '40 years'")
		case "40_49":
			conditions = append(conditions, "m.birth_date <= CURRENT_DATE - INTERVAL '40 years' AND m.birth_date > CURRENT_DATE - INTERVAL '50 years'")
		case "50_59":
			conditions = append(conditions, "m.birth_date <= CURRENT_DATE - INTERVAL '50 years' AND m.birth_date > CURRENT_DATE - INTERVAL '60 years'")
		case "60_PLUS":
			conditions = append(conditions, "m.birth_date <= CURRENT_DATE - INTERVAL '60 years'")
		}
	}
	if q.From != nil {
		args = append(args, *q.From)
		conditions = append(conditions, fmt.Sprintf("ra.assessed_at >= $%d", len(args)))
	}
	if q.To != nil {
		args = append(args, *q.To)
		conditions = append(conditions, fmt.Sprintf("ra.assessed_at <= $%d", len(args)))
	}

	return args, conditions
}

type Overview struct {
	Employees     int
	FamilyMembers int
	Surveyed      int
	Wearable30d   int
	RecentBP      int
	RecentGlucose int
	Calculated    int
	AsOf          time.Time
}

func (s *Store) Overview(ctx context.Context, organizationID string) (Overview, error) {
	asOf, err := s.DataAsOf(ctx, organizationID)
	if err != nil {
		return Overview{}, err
	}

	var overview Overview
	overview.AsOf = asOf
	err = s.pool.QueryRow(ctx,
		`SELECT
		   (SELECT count(*) FROM members m WHERE m.organization_id = $1 AND m.member_type = 'EMPLOYEE'),
		   (SELECT count(*) FROM members m WHERE m.organization_id = $1 AND m.member_type = 'FAMILY'),
		   (SELECT count(*) FROM members m WHERE m.organization_id = $1 AND m.member_type = 'EMPLOYEE'
		      AND EXISTS (SELECT 1 FROM surveys s WHERE s.member_id = m.id AND s.status = 'COMPLETED')),
		   (SELECT count(DISTINCT w.member_id) FROM wearable_daily w JOIN members m ON m.id = w.member_id
		      WHERE m.organization_id = $1 AND m.member_type = 'EMPLOYEE' AND w.date >= $2::date - 30),
		   (SELECT count(DISTINCT o.member_id) FROM medical_observations o JOIN members m ON m.id = o.member_id
		      WHERE m.organization_id = $1 AND m.member_type = 'EMPLOYEE' AND o.type = 'SYSTOLIC_BP'
		        AND o.observed_at >= $2 - INTERVAL '180 days'),
		   (SELECT count(DISTINCT o.member_id) FROM medical_observations o JOIN members m ON m.id = o.member_id
		      WHERE m.organization_id = $1 AND m.member_type = 'EMPLOYEE' AND o.type = 'FASTING_GLUCOSE'
		        AND o.observed_at >= $2 - INTERVAL '180 days'),
		   (SELECT count(DISTINCT ra.member_id) FROM risk_assessments ra JOIN members m ON m.id = ra.member_id
		      WHERE m.organization_id = $1 AND m.member_type = 'EMPLOYEE'
		        AND ra.model = 'FINDRISC' AND ra.status = 'CALCULATED')`,
		organizationID, asOf,
	).Scan(
		&overview.Employees, &overview.FamilyMembers, &overview.Surveyed,
		&overview.Wearable30d, &overview.RecentBP, &overview.RecentGlucose, &overview.Calculated,
	)

	return overview, err
}

func (s *Store) RiskDistribution(ctx context.Context, organizationID string, query AssessmentQuery) (map[string]int, int, error) {
	args := []any{organizationID}
	conditions := []string{"m.organization_id = $1", "m.member_type = 'EMPLOYEE'", "ra.model = 'FINDRISC'", "ra.status = 'CALCULATED'"}
	args, conditions = query.apply(args, conditions)
	sql := fmt.Sprintf(
		`WITH latest AS (
		   SELECT DISTINCT ON (m.id) m.id AS member_id, ra.risk_level
		   FROM members m
		   JOIN risk_assessments ra ON ra.member_id = m.id
		   WHERE %s
		   ORDER BY m.id, ra.assessed_at DESC
		 )
		 SELECT risk_level, count(*) FROM latest GROUP BY risk_level`,
		joinAnd(conditions),
	)

	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}

	defer rows.Close()

	distribution := map[string]int{}
	total := 0
	for rows.Next() {
		var level *string
		var count int
		if err := rows.Scan(&level, &count); err != nil {
			return nil, 0, err
		}
		if level != nil {
			distribution[*level] = count
		}
		total += count
	}

	return distribution, total, rows.Err()
}

type FactorCount struct {
	Code    string
	LabelRU string
	Count   int
}

type RiskFactorStats struct {
	Denominator int
	Factors     []FactorCount
	Smoking     int
}

func (s *Store) RiskFactors(ctx context.Context, organizationID string, query AssessmentQuery) (RiskFactorStats, error) {
	args := []any{organizationID}
	conditions := []string{"m.organization_id = $1", "m.member_type = 'EMPLOYEE'", "ra.model = 'FINDRISC'", "ra.status = 'CALCULATED'"}
	args, conditions = query.apply(args, conditions)
	latest := fmt.Sprintf(
		`WITH latest AS (
		   SELECT DISTINCT ON (m.id) m.id AS member_id, ra.id AS assessment_id
		   FROM members m
		   JOIN risk_assessments ra ON ra.member_id = m.id
		   WHERE %s
		   ORDER BY m.id, ra.assessed_at DESC
		 )`,
		joinAnd(conditions),
	)

	var stats RiskFactorStats
	rows, err := s.pool.Query(ctx,
		latest+` SELECT rf.factor_code, rf.label_ru, count(*)
		 FROM latest l JOIN risk_factors rf ON rf.risk_assessment_id = l.assessment_id
		 WHERE rf.points > 0
		 GROUP BY rf.factor_code, rf.label_ru
		 ORDER BY count(*) DESC`,
		args...,
	)
	if err != nil {
		return RiskFactorStats{}, err
	}

	for rows.Next() {
		var item FactorCount
		if err := rows.Scan(&item.Code, &item.LabelRU, &item.Count); err != nil {
			rows.Close()
			return RiskFactorStats{}, err
		}
		stats.Factors = append(stats.Factors, item)
	}

	rows.Close()

	if err := rows.Err(); err != nil {
		return RiskFactorStats{}, err
	}

	err = s.pool.QueryRow(ctx, latest+` SELECT count(*) FROM latest`, args...).Scan(&stats.Denominator)
	if err != nil {
		return RiskFactorStats{}, err
	}

	err = s.pool.QueryRow(ctx, latest+`,
		smoking AS (
		  SELECT DISTINCT ON (s.member_id) s.member_id, s.smoking
		  FROM surveys s WHERE s.status = 'COMPLETED'
		  ORDER BY s.member_id, s.completed_at DESC
		)
		SELECT count(*) FILTER (WHERE sm.smoking = true)
		FROM latest l LEFT JOIN smoking sm ON sm.member_id = l.member_id`,
		args...,
	).Scan(&stats.Smoking)
	if err != nil {
		return RiskFactorStats{}, err
	}

	return stats, nil
}

type CohortRow struct {
	Department  string
	Denominator int
	HighRisk    int
}

func (s *Store) DepartmentCohorts(ctx context.Context, organizationID string, query AssessmentQuery) ([]CohortRow, error) {
	args := []any{organizationID}
	conditions := []string{"m.organization_id = $1", "m.member_type = 'EMPLOYEE'", "ra.model = 'FINDRISC'", "ra.status = 'CALCULATED'"}
	args, conditions = query.apply(args, conditions)
	sql := fmt.Sprintf(
		`WITH latest AS (
		   SELECT DISTINCT ON (m.id) m.id AS member_id, m.department, ra.risk_level
		   FROM members m
		   JOIN risk_assessments ra ON ra.member_id = m.id
		   WHERE %s
		   ORDER BY m.id, ra.assessed_at DESC
		 )
		 SELECT COALESCE(department, 'Без подразделения'), count(*),
		   count(*) FILTER (WHERE risk_level IN ('HIGH', 'VERY_HIGH'))
		 FROM latest GROUP BY department ORDER BY department`,
		joinAnd(conditions),
	)

	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := []CohortRow{}
	for rows.Next() {
		var item CohortRow
		if err := rows.Scan(&item.Department, &item.Denominator, &item.HighRisk); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (s *Store) ListPrograms(ctx context.Context, organizationID string) ([]domain.PreventionProgram, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, name, description, target_risk_model, target_min_level,
		   default_cost_per_participant_rub::float8, default_cost_per_participant_rub::text, is_active
		 FROM prevention_programs
		 WHERE organization_id = $1 AND is_active = true
		 ORDER BY name`,
		organizationID,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := []domain.PreventionProgram{}
	for rows.Next() {
		var item domain.PreventionProgram
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.TargetRiskModel, &item.TargetMinLevel, &item.DefaultCostPerParticipant, &item.DefaultCostPerParticipantSt, &item.IsActive); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (s *Store) EnsurePrograms(ctx context.Context, organizationID string) error {
	programs := []struct {
		Name        string
		Description string
		Target      string
		Cost        string
	}{
		{
			Name:        "Профилактика диабета 2 типа",
			Description: "Структурированная программа образа жизни для сотрудников с высоким и очень высоким риском.",
			Target:      "HIGH",
			Cost:        "12000.00",
		},
		{
			Name:        "Корпоративная программа активности",
			Description: "Поддержка ежедневной физической активности, командные шаги и консультации.",
			Target:      "MODERATE",
			Cost:        "6000.00",
		},
		{
			Name:        "Консультация по питанию",
			Description: "Индивидуальная профилактическая консультация по сбалансированному питанию.",
			Target:      "SLIGHTLY_ELEVATED",
			Cost:        "4500.00",
		},
	}

	for _, program := range programs {
		_, err := s.pool.Exec(ctx,
			`INSERT INTO prevention_programs (organization_id, name, description, target_risk_model, target_min_level, default_cost_per_participant_rub)
			 SELECT $1, $2, $3, 'FINDRISC', $4, $5
			 WHERE NOT EXISTS (
			   SELECT 1 FROM prevention_programs WHERE organization_id = $1 AND name = $2
			 )`,
			organizationID, program.Name, program.Description, program.Target, program.Cost,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func joinAnd(conditions []string) string {
	result := ""
	for index, condition := range conditions {
		if index > 0 {
			result += " AND "
		}
		result += condition
	}

	return result
}
