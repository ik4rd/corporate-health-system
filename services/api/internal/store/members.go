package store

import (
	"context"

	"github.com/wellora/wellora/services/api/internal/domain"
)

const memberColumns = `id::text, organization_id::text, external_id, member_type, employee_member_id::text,
	relation, department, sex, birth_date, height_cm::float8, weight_kg::float8, waist_cm::float8,
	coverage_started_at, coverage_ended_at, created_at`

func scanMember(row interface{ Scan(...any) error }) (domain.Member, error) {
	var member domain.Member
	err := row.Scan(
		&member.ID, &member.OrganizationID, &member.ExternalID, &member.MemberType, &member.EmployeeMemberID,
		&member.Relation, &member.Department, &member.Sex, &member.BirthDate, &member.HeightCm,
		&member.WeightKg, &member.WaistCm, &member.CoverageStart, &member.CoverageEnd, &member.CreatedAt,
	)

	return member, err
}

func (s *Store) GetMember(ctx context.Context, organizationID, memberID string) (domain.Member, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+memberColumns+` FROM members WHERE organization_id = $1 AND id = $2`,
		organizationID, memberID,
	)

	member, err := scanMember(row)
	if err != nil {
		return domain.Member{}, mapNotFound(err)
	}

	return member, nil
}

func (s *Store) GetMemberByExternalID(ctx context.Context, organizationID, externalID string) (domain.Member, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+memberColumns+` FROM members WHERE organization_id = $1 AND external_id = $2`,
		organizationID, externalID,
	)

	member, err := scanMember(row)
	if err != nil {
		return domain.Member{}, mapNotFound(err)
	}

	return member, nil
}

func (s *Store) UpdateMemberMeasurements(ctx context.Context, organizationID, memberID string, heightCm, weightKg, waistCm *float64) (domain.Member, error) {
	row := s.pool.QueryRow(ctx,
		`UPDATE members SET height_cm = $3, weight_kg = $4, waist_cm = $5
		 WHERE organization_id = $1 AND id = $2
		 RETURNING `+memberColumns,
		organizationID, memberID, heightCm, weightKg, waistCm,
	)

	member, err := scanMember(row)
	if err != nil {
		return domain.Member{}, mapNotFound(err)
	}

	return member, nil
}

func (s *Store) ListDepartments(ctx context.Context, organizationID string) ([]string, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT DISTINCT department FROM members
		 WHERE organization_id = $1 AND department IS NOT NULL
		 ORDER BY department`,
		organizationID,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	departments := []string{}
	for rows.Next() {
		var department string
		if err := rows.Scan(&department); err != nil {
			return nil, err
		}
		departments = append(departments, department)
	}

	return departments, rows.Err()
}

func (s *Store) GetFamily(ctx context.Context, organizationID, employeeMemberID string) ([]domain.Member, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+memberColumns+` FROM members
		 WHERE organization_id = $1 AND employee_member_id = $2
		 ORDER BY birth_date`,
		organizationID, employeeMemberID,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var members []domain.Member
	for rows.Next() {
		member, err := scanMember(rows)
		if err != nil {
			return nil, err
		}
		members = append(members, member)
	}

	return members, rows.Err()
}

type MemberUpsert struct {
	ID               string
	OrganizationID   string
	ExternalID       string
	MemberType       string
	EmployeeMemberID *string
	Relation         string
	Department       *string
	Sex              string
	BirthDate        string
	HeightCm         *float64
	WeightKg         *float64
	WaistCm          *float64
	CoverageStart    string
	CoverageEnd      *string
	CreatedAt        string
}

func (s *Store) UpsertMembers(ctx context.Context, items []MemberUpsert) (created, updated int, err error) {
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
			`INSERT INTO members (id, organization_id, external_id, member_type, employee_member_id,
			   relation, department, sex, birth_date, height_cm, weight_kg, waist_cm,
			   coverage_started_at, coverage_ended_at, created_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
			 ON CONFLICT (id) DO UPDATE SET
			   external_id = EXCLUDED.external_id,
			   member_type = EXCLUDED.member_type,
			   employee_member_id = EXCLUDED.employee_member_id,
			   relation = EXCLUDED.relation,
			   department = EXCLUDED.department,
			   sex = EXCLUDED.sex,
			   birth_date = EXCLUDED.birth_date,
			   height_cm = EXCLUDED.height_cm,
			   weight_kg = EXCLUDED.weight_kg,
			   waist_cm = EXCLUDED.waist_cm,
			   coverage_started_at = EXCLUDED.coverage_started_at,
			   coverage_ended_at = EXCLUDED.coverage_ended_at
			 RETURNING (xmax = 0)`,
			item.ID, item.OrganizationID, item.ExternalID, item.MemberType, item.EmployeeMemberID,
			item.Relation, item.Department, item.Sex, item.BirthDate, item.HeightCm, item.WeightKg,
			item.WaistCm, item.CoverageStart, item.CoverageEnd, item.CreatedAt,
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
