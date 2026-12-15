package store

import (
	"context"
	"fmt"

	"github.com/wellora/wellora/services/api/internal/domain"
)

const activeUserSelect = `SELECT u.id::text, u.organization_id::text, u.member_id::text, u.email, u.password_hash, u.role, u.is_active
	FROM users u
	LEFT JOIN members m ON m.id = u.member_id AND m.organization_id = u.organization_id AND m.member_type = 'EMPLOYEE'
	WHERE u.is_active AND (
		(u.role = 'EMPLOYEE' AND m.id IS NOT NULL)
		OR (u.role IN ('EMPLOYER', 'INSURER') AND u.member_id IS NULL)
	)`

const (
	demoOrganizationID     = "fb20ce37-ec97-5e2d-ac5c-335075228700"
	demoEmployeeExternalID = "EMP-000001"
)

func demoEmail(role domain.Role) string {
	switch role {
	case domain.RoleEmployee:
		return "employee@demo.ru"
	case domain.RoleEmployer:
		return "employer@demo.ru"
	case domain.RoleInsurer:
		return "insurer@demo.ru"
	default:
		return ""
	}
}

func scanUser(row interface{ Scan(...any) error }) (domain.User, error) {
	var user domain.User
	if err := row.Scan(&user.ID, &user.OrganizationID, &user.MemberID, &user.Email, &user.PasswordHash, &user.Role, &user.IsActive); err != nil {
		return domain.User{}, mapNotFound(err)
	}

	return user, nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	return scanUser(s.pool.QueryRow(ctx, activeUserSelect+` AND lower(u.email) = lower($1)`, email))
}

func (s *Store) GetSessionUser(ctx context.Context, id, organizationID string, role domain.Role, memberID *string) (domain.User, error) {
	return scanUser(s.pool.QueryRow(ctx, activeUserSelect+`
		 AND u.id = $1 AND u.organization_id = $2 AND u.role = $3 AND u.member_id IS NOT DISTINCT FROM $4`,
		id, organizationID, role, memberID,
	))
}

func (s *Store) GetDemoUser(ctx context.Context, role domain.Role) (domain.User, error) {
	email := demoEmail(role)
	if email == "" {
		return domain.User{}, ErrNotFound
	}

	return scanUser(s.pool.QueryRow(ctx, activeUserSelect+`
		 AND u.organization_id = $1 AND u.email = $2 AND u.role = $3
		 AND (u.role <> 'EMPLOYEE' OR m.external_id = $4)`,
		demoOrganizationID, email, role, demoEmployeeExternalID,
	))
}

func (s *Store) GetOrganization(ctx context.Context, id string) (domain.Organization, error) {
	var organization domain.Organization
	err := s.pool.QueryRow(ctx,
		`SELECT id::text, name, slug FROM organizations WHERE id = $1`,
		id,
	).Scan(&organization.ID, &organization.Name, &organization.Slug)
	if err != nil {
		return domain.Organization{}, mapNotFound(err)
	}

	return organization, nil
}

func (s *Store) EnsureDemoUser(
	ctx context.Context,
	organizationID string,
	memberID *string,
	passwordHash string,
	role domain.Role,
) error {
	email := demoEmail(role)
	if email == "" || organizationID != demoOrganizationID || (role == domain.RoleEmployee) != (memberID != nil) {
		return fmt.Errorf("invalid demo account binding for role %q", role)
	}

	tag, err := s.pool.Exec(ctx,
		`INSERT INTO users (organization_id, member_id, email, password_hash, role)
		 SELECT $1::uuid, $2::uuid, $3::text, $4::text, $5::text
		 WHERE ($5 <> 'EMPLOYEE' OR EXISTS (
		   SELECT 1 FROM members WHERE id = $2 AND organization_id = $1 AND member_type = 'EMPLOYEE' AND external_id = $6
		 )) AND NOT EXISTS (
		   SELECT 1 FROM users WHERE lower(email) = $3 AND email <> $3
		 )
		 ON CONFLICT (email) DO UPDATE SET password_hash = EXCLUDED.password_hash
		 WHERE users.is_active AND users.organization_id = EXCLUDED.organization_id
		   AND users.role = EXCLUDED.role AND users.member_id IS NOT DISTINCT FROM EXCLUDED.member_id`,
		organizationID, memberID, email, passwordHash, role, demoEmployeeExternalID,
	)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("demo account %q could not be seeded: inactive, invalid member, or conflicting binding", email)
	}

	return nil
}

type OrganizationUpsert struct {
	ID        string
	Name      string
	Slug      string
	CreatedAt string
}

func (s *Store) UpsertOrganizations(ctx context.Context, items []OrganizationUpsert) (created, updated int, err error) {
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
			`INSERT INTO organizations (id, name, slug, created_at)
			 VALUES ($1,$2,$3,$4)
			 ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, slug = EXCLUDED.slug
			 RETURNING (xmax = 0)`,
			item.ID, item.Name, item.Slug, item.CreatedAt,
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
