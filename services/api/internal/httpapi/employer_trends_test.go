package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wellora/wellora/services/api/internal/store"
)

func TestAssessmentQueryRejectsReversedDates(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/?from=2024-02-29&to=2024-02-28", nil)
	w := httptest.NewRecorder()
	if _, ok := parseAssessmentQuery(w, r); ok || w.Code != http.StatusBadRequest {
		t.Fatalf("reversed dates: ok=%v, status=%d", ok, w.Code)
	}
}

func TestTrendRange(t *testing.T) {
	asOf := time.Date(2024, 7, 31, 12, 30, 0, 0, time.UTC)
	leapDayEnd := time.Date(2024, 2, 29, 23, 59, 59, 999999999, time.UTC)
	for _, tc := range []struct {
		query, wantFrom string
		wantTo          time.Time
	}{
		{"", "2024-02-01", asOf},
		{"months=12", "2023-08-01", asOf},
		{"months=18", "2023-02-01", asOf},
		{"to=2024-02-29", "2023-09-01", leapDayEnd},
		{"from=2024-02-29&to=2024-02-29", "2024-02-01", leapDayEnd},
	} {
		r := httptest.NewRequest(http.MethodGet, "/?"+tc.query, nil)
		from, to, ok := parseTrendRange(httptest.NewRecorder(), r, asOf)
		if !ok || from.Format("2006-01-02") != tc.wantFrom || to != tc.wantTo {
			t.Errorf("%q: got %v to %v (ok=%v), want %s to %v", tc.query, from, to, ok, tc.wantFrom, tc.wantTo)
		}
	}
	for _, query := range []string{"from=2024-02-29&to=2024-02-28", "from=2024-08-01", "to=2024-02-30", "months=0", "months=25", "months=abc"} {
		r := httptest.NewRequest(http.MethodGet, "/?"+query, nil)
		w := httptest.NewRecorder()
		if _, _, ok := parseTrendRange(w, r, asOf); ok || w.Code != http.StatusBadRequest {
			t.Errorf("%q: ok=%v, status=%d", query, ok, w.Code)
		}
	}
}

func TestTrendItemsCarryLatestThroughCutoff(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 3, 15, 12, 0, 0, 0, time.UTC)
	items := trendItems(from, to, []store.TrendAssessment{
		{MemberID: "a", AssessedAt: from.Add(-time.Hour), RiskLevel: "HIGH", Completeness: 0.5},
		{MemberID: "b", AssessedAt: from, RiskLevel: "VERY_HIGH", Completeness: 1},
		{MemberID: "a", AssessedAt: to, RiskLevel: "LOW", Completeness: 1},
		{MemberID: "b", AssessedAt: to.Add(time.Second), RiskLevel: "LOW", Completeness: 0.5},
	}, 1)
	if len(items) != 3 {
		t.Fatalf("got %d months, want 3", len(items))
	}
	for i, month := range []string{"2024-01", "2024-02", "2024-03"} {
		fields := aggregateJSON(t, items[i])
		requireJSONField(t, fields, "month", `"`+month+`"`)
		requireJSONField(t, fields, "denominator", "2")
		requireJSONField(t, fields, "high_risk_numerator", []string{"2", "2", "1"}[i])
		requireJSONField(t, fields, "completeness", []string{"0.75", "0.75", "1"}[i])
	}
}
