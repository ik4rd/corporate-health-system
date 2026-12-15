package store

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wellora/wellora/services/api/internal/domain"
	"github.com/wellora/wellora/services/api/internal/migrator"
)

func surveyFixture(t *testing.T) (context.Context, *Store, string) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run against disposable PostgreSQL")
	}
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") ||
		u.Hostname() != "127.0.0.1" || u.Port() == "" || u.Port() == "5432" || u.Path != "/survey_test" {
		t.Fatal("expected the disposable survey_test database on a loopback port")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)
	schema := fmt.Sprintf("surveys_%d", time.Now().UnixNano())
	u.RawQuery = url.Values{
		"sslmode":          {"disable"},
		"search_path":      {schema},
		"application_name": {schema},
	}.Encode()
	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	if err := migrator.Up(u.String()); err != nil {
		t.Fatal(err)
	}
	var memberID string
	err = pool.QueryRow(ctx, `WITH org AS (
		INSERT INTO organizations (name, slug) VALUES ('Test', 'test') RETURNING id
	) INSERT INTO members (organization_id, external_id, member_type, relation, department, sex, birth_date, coverage_started_at)
	  SELECT id, 'test', 'EMPLOYEE', 'SELF', 'Test', 'FEMALE', '1990-01-01', current_date FROM org
	  RETURNING id::text`).Scan(&memberID)
	if err != nil {
		t.Fatal(err)
	}
	return ctx, New(pool), memberID
}

func waitForSurveyWriters(t *testing.T, ctx context.Context, s *Store, want int) {
	t.Helper()
	for {
		var waiting int
		err := s.pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE application_name = current_setting('application_name') AND wait_event_type = 'Lock'`).Scan(&waiting)
		if err != nil {
			t.Fatalf("waiting for %d blocked writers: %v", want, err)
		}
		if waiting == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestSurveyConcurrentFirstSaves(t *testing.T) {
	ctx, s, memberID := surveyFixture(t)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT 1 FROM members WHERE id = $1 FOR UPDATE`, memberID); err != nil {
		t.Fatal(err)
	}
	ids := make(chan string, 2)
	for _, smoking := range []bool{false, true} {
		go func() {
			draft, err := s.UpsertDraft(ctx, memberID, SurveyFields{Smoking: &smoking})
			if err != nil || draft.Status != "DRAFT" || draft.Smoking == nil || *draft.Smoking != smoking {
				t.Errorf("save smoking=%t returned %+v, %v", smoking, draft, err)
			}
			ids <- draft.ID
		}()
	}
	waitForSurveyWriters(t, ctx, s, 2)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	first, second := <-ids, <-ids
	var count int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM surveys WHERE member_id = $1 AND status = 'DRAFT'`, memberID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 || first != second {
		t.Fatalf("got %d drafts, returned IDs %q and %q", count, first, second)
	}
}

func TestSurveySaveRacingCompletion(t *testing.T) {
	ctx, s, memberID := surveyFixture(t)
	smoking := true
	original, err := s.UpsertDraft(ctx, memberID, SurveyFields{Smoking: &smoking})
	if err != nil {
		t.Fatal(err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT 1 FROM surveys WHERE id = $1 FOR UPDATE`, original.ID); err != nil {
		t.Fatal(err)
	}
	completed := make(chan error, 1)
	go func() {
		_, err := s.CompleteLatestDraft(ctx, memberID)
		completed <- err
	}()
	waitForSurveyWriters(t, ctx, s, 1)
	saved := make(chan domain.Survey, 1)
	go func() {
		draft, err := s.UpsertDraft(ctx, memberID, SurveyFields{})
		if err != nil {
			t.Error(err)
		}
		saved <- draft
	}()
	waitForSurveyWriters(t, ctx, s, 2)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	draft := <-saved
	if err := <-completed; err != nil {
		t.Fatal(err)
	}
	done, err := s.LatestCompletedSurvey(ctx, memberID, time.Now().Add(time.Hour))
	if err != nil || done.ID != original.ID || done.Smoking == nil || !*done.Smoking {
		t.Errorf("completed answers changed: %+v, %v", done, err)
	}
	if draft.Status != "DRAFT" || draft.ID == original.ID || draft.Smoking != nil {
		t.Errorf("expected a new empty draft, got %+v", draft)
	}
}

func TestSurveyWritesReturnChangedRow(t *testing.T) {
	ctx, s, memberID := surveyFixture(t)
	_, err := s.pool.Exec(ctx, `INSERT INTO surveys (member_id, survey_type, status, completed_at)
		VALUES ($1, 'FINDRISC', 'COMPLETED', now() + interval '1 day')`, memberID)
	if err != nil {
		t.Fatal(err)
	}
	draft, err := s.UpsertDraft(ctx, memberID, SurveyFields{})
	if err != nil || draft.Status != "DRAFT" || draft.CompletedAt != nil {
		t.Fatalf("expected inserted draft, got %+v, %v", draft, err)
	}
	smoking := false
	updated, err := s.UpsertDraft(ctx, memberID, SurveyFields{Smoking: &smoking})
	if err != nil || updated.ID != draft.ID || updated.Smoking == nil || *updated.Smoking {
		t.Fatalf("expected updated draft, got %+v, %v", updated, err)
	}
	done, err := s.CompleteLatestDraft(ctx, memberID)
	if err != nil || done.ID != draft.ID || done.Status != "COMPLETED" || done.CompletedAt == nil {
		t.Fatalf("expected completed draft, got %+v, %v", done, err)
	}
	if _, err := s.CompleteLatestDraft(ctx, memberID); err != ErrNoDraft {
		t.Fatalf("repeat completion: got %v, want ErrNoDraft", err)
	}
	latest, err := s.LatestCompletedSurvey(ctx, memberID, *done.CompletedAt)
	if err != nil || latest.ID != done.ID {
		t.Fatalf("future survey selected: %s, %v", latest.ID, err)
	}
}
