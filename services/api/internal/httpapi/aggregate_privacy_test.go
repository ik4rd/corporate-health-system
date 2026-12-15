package httpapi

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/wellora/wellora/services/api/internal/store"
)

func aggregateJSON(t *testing.T, payload any) map[string]json.RawMessage {
	t.Helper()
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	return fields
}

func requireJSONField(t *testing.T, fields map[string]json.RawMessage, key, want string) {
	t.Helper()
	if got := string(fields[key]); got != want {
		t.Errorf("%s = %s, want %s", key, got, want)
	}
}

func TestSmallAggregatePayloadsUseOnlyCohortEnvelope(t *testing.T) {
	for _, tc := range []struct {
		name    string
		payload any
	}{
		{"overview", overviewPayload(store.Overview{Employees: 9}, "Demo", 10)},
		{"distribution", distributionPayload(map[string]int{"LOW": 9}, 9, 10)},
		{"factors", riskFactorsPayload(store.RiskFactorStats{Denominator: 9}, 10)},
		{"cohorts", cohortsPayload([]store.CohortRow{{Department: "IT", Denominator: 9}}, store.AssessmentQuery{Department: "IT"}, 10)},
		{"no matching cohort", cohortsPayload(nil, store.AssessmentQuery{}, 10)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := aggregateJSON(t, tc.payload)
			requireJSONField(t, fields, "suppressed", "true")
			var bucket string
			if err := json.Unmarshal(fields["cohort_size_bucket"], &bucket); err != nil || bucket != "<10" {
				t.Errorf("unexpected cohort bucket: %s", fields["cohort_size_bucket"])
			}
			if len(fields) != 3 || len(fields["message"]) == 0 {
				t.Errorf("unexpected suppression fields: %v", fields)
			}
		})
	}
}

func TestOverviewKeepsOnlyPublishableMetrics(t *testing.T) {
	fields := aggregateJSON(t, overviewPayload(store.Overview{
		Employees: 100, FamilyMembers: 9, Surveyed: 92, Wearable30d: 10,
		RecentBP: 0, RecentGlucose: 8, Calculated: 60,
	}, "Demo", 10))
	requireJSONField(t, fields, "suppressed", "false")
	requireJSONField(t, fields, "total_employees", "100")
	for _, key := range []string{"total_family_members", "completed_surveys", "recent_glucose"} {
		requireJSONField(t, fields, key, "null")
	}
	for key, count := range map[string]string{"wearable_30d": "10", "recent_bp": "0", "calculated_findrisc": "60"} {
		var metric map[string]json.RawMessage
		if err := json.Unmarshal(fields[key], &metric); err != nil {
			t.Fatal(err)
		}
		requireJSONField(t, metric, "numerator", count)
		requireJSONField(t, metric, "denominator", "100")
	}
}

func TestDistributionRelease(t *testing.T) {
	for _, tc := range []struct {
		name         string
		counts       map[string]int
		wantItems    bool
		wantHighRisk string
	}{
		{"publishable levels", map[string]int{"LOW": 65, "MODERATE": 15, "HIGH": 20}, true, "20"},
		{"withheld detail with publishable rollup", map[string]int{"LOW": 85, "HIGH": 12, "VERY_HIGH": 3}, false, "15"},
		{"withheld detail and rollup", map[string]int{"LOW": 94, "HIGH": 6}, false, ""},
		{"true zero rollup", map[string]int{"LOW": 100}, true, "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := aggregateJSON(t, distributionPayload(tc.counts, 100, 10))
			requireJSONField(t, fields, "suppressed", "false")
			requireJSONField(t, fields, "denominator", "100")
			if !tc.wantItems {
				requireJSONField(t, fields, "items", "null")
			} else {
				var items []map[string]json.RawMessage
				if err := json.Unmarshal(fields["items"], &items); err != nil || len(items) != 5 {
					t.Fatalf("items = %s, want five numeric levels", fields["items"])
				}
				requireJSONField(t, items[1], "numerator", "0")
			}
			if tc.wantHighRisk == "" {
				requireJSONField(t, fields, "high_risk", "null")
			} else {
				var metric map[string]json.RawMessage
				if err := json.Unmarshal(fields["high_risk"], &metric); err != nil {
					t.Fatal(err)
				}
				requireJSONField(t, metric, "numerator", tc.wantHighRisk)
			}
		})
	}
}

func TestFactorsKeepWithheldOutcomesDistinctFromZero(t *testing.T) {
	fields := aggregateJSON(t, riskFactorsPayload(store.RiskFactorStats{
		Denominator: 100,
		Factors: []store.FactorCount{
			{Code: "BMI", LabelRU: "BMI (old)", Count: 58},
			{Code: "BMI", LabelRU: "BMI", Count: 40},
			{Code: "WAIST", Count: 10},
		},
		Smoking: 9,
	}, 10))
	requireJSONField(t, fields, "smoking", "null")
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(fields["items"], &items); err != nil || len(items) != 5 {
		t.Fatalf("expected factor rows, got %s", fields["items"])
	}
	requireJSONField(t, items[0], "numerator", "0")
	requireJSONField(t, items[0], "suppressed", "false")
	requireJSONField(t, items[1], "numerator", "null")
	requireJSONField(t, items[1], "rate", "null")
	requireJSONField(t, items[1], "suppressed", "true")
	requireJSONField(t, items[2], "numerator", "10")
}

func TestCohortBreakdownRelease(t *testing.T) {
	query := store.AssessmentQuery{}
	fields := aggregateJSON(t, cohortsPayload([]store.CohortRow{
		{Department: "IT", Denominator: 30, HighRisk: 10},
		{Department: "Sales", Denominator: 9, HighRisk: 0},
	}, query, 10))
	requireJSONField(t, fields, "suppressed", "false")
	requireJSONField(t, fields, "items", "null")

	for _, tc := range []struct {
		name       string
		salesHigh  int
		wantHidden bool
	}{
		{"publishable departments", 0, false},
		{"small complement withholds all outcomes", 26, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := aggregateJSON(t, cohortsPayload([]store.CohortRow{
				{Department: "IT", Denominator: 30, HighRisk: 10},
				{Department: "Sales", Denominator: 30, HighRisk: tc.salesHigh},
			}, query, 10))
			var items []map[string]json.RawMessage
			if err := json.Unmarshal(fields["items"], &items); err != nil || len(items) != 2 {
				t.Fatalf("expected two departments, got %s", fields["items"])
			}
			for _, item := range items {
				requireJSONField(t, item, "denominator", "30")
				if tc.wantHidden {
					requireJSONField(t, item, "suppressed", "true")
					requireJSONField(t, item, "high_risk", "null")
					requireJSONField(t, item, "high_risk_rate", "null")
				}
			}
			if !tc.wantHidden {
				requireJSONField(t, items[0], "high_risk", "10")
				requireJSONField(t, items[1], "high_risk", "0")
			}
		})
	}
}

func TestTrendMonthRelease(t *testing.T) {
	month := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name       string
		base, high int
	}{
		{"small cohort", 9, 0},
		{"small outcome", 40, 9},
		{"small complement", 40, 31},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := aggregateJSON(t, trendItem(month, tc.base, tc.high, float64(tc.base), 10))
			requireJSONField(t, fields, "month", `"2026-09"`)
			requireJSONField(t, fields, "suppressed", "true")
			for _, key := range []string{"denominator", "high_risk_numerator", "high_risk_rate", "completeness"} {
				requireJSONField(t, fields, key, "null")
			}
		})
	}
	fields := aggregateJSON(t, trendItem(month, 20, 10, 20, 10))
	requireJSONField(t, fields, "suppressed", "false")
	requireJSONField(t, fields, "denominator", "20")
	requireJSONField(t, fields, "high_risk_numerator", "10")
	requireJSONField(t, fields, "high_risk_rate", "0.5")
	requireJSONField(t, fields, "completeness", "1")
}
