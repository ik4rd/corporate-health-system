package store

import (
	"testing"
	"time"

	"github.com/wellora/wellora/services/api/internal/domain"
)

func TestAssessmentRollback(t *testing.T) {
	ctx, s, memberID := surveyFixture(t)
	assessment := domain.RiskAssessment{
		MemberID: memberID, Model: "FINDRISC", ModelVersion: "findrisc-v1",
		AssessedAt: time.Now(), Status: "INSUFFICIENT_DATA",
	}
	recs := []domain.Recommendation{{Code: "MISSING_DATA", Priority: "INVALID"}}
	if _, err := s.InsertAssessment(ctx, assessment, nil, recs); err == nil {
		t.Fatal("accepted invalid recommendation priority")
	}
	var count int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM risk_assessments WHERE member_id = $1`, memberID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("assessments after rollback: %d, %v", count, err)
	}
	recs[0].Priority = "LOW"
	if _, err := s.InsertAssessment(ctx, assessment, nil, recs); err != nil {
		t.Fatal(err)
	}
	if items, err := s.Recommendations(ctx, memberID); err != nil || len(items) != 1 {
		t.Fatalf("recommendations after retry: %d, %v", len(items), err)
	}
}

func TestObservationEndDate(t *testing.T) {
	ctx, s, memberID := surveyFixture(t)
	_, err := s.pool.Exec(ctx, `INSERT INTO medical_observations (member_id, type, value_numeric, unit, source, observed_at)
		VALUES ($1, 'WEIGHT', 70, 'kg', 'SURVEY', '2026-03-31 23:59:59.999999Z'),
		       ($1, 'WEIGHT', 71, 'kg', 'SURVEY', '2026-04-01 00:00:00Z')`, memberID)
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC)
	to := from.Add(24*time.Hour - time.Nanosecond)
	items, err := s.ListObservations(ctx, memberID, "", &from, &to)
	if err != nil || len(items) != 1 || items[0].Value != 70 {
		t.Fatalf("last day: %v, %v", items, err)
	}
}
