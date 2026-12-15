package calccore

import (
	"encoding/json"
	"testing"
)

func TestEvaluateCohortSuppressesSmallGroup(t *testing.T) {
	for _, tc := range []struct {
		name          string
		size, minimum int
		bucket        string
	}{
		{"empty", 0, 10, "<10"},
		{"below threshold", 9, 10, "<10"},
		{"configured threshold", 6, 7, "<7"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := EvaluateCohort(tc.size, tc.minimum)
			payload, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(payload, &fields); err != nil {
				t.Fatal(err)
			}
			if len(fields) != 3 || string(fields["suppressed"]) != "true" ||
				result.CohortSize != tc.bucket || len(fields["cohort_size_bucket"]) == 0 || result.Message == "" || len(fields["message"]) == 0 {
				t.Errorf("response = %s, want only suppression flag, bucket %s and a message", payload, tc.bucket)
			}
		})
	}
}

func TestEvaluateCohortAllowsThreshold(t *testing.T) {
	result := EvaluateCohort(10, 10)
	if result.Suppressed {
		t.Fatal("cohort of 10 must be returned")
	}
	if result.CohortSize != ">=10" {
		t.Errorf("bucket = %q", result.CohortSize)
	}
}

func TestCountSuppressed(t *testing.T) {
	if CountSuppressed(0, 10) {
		t.Error("zero must not be suppressed")
	}
	if !CountSuppressed(1, 10) {
		t.Error("one must be suppressed")
	}
	if CountSuppressed(10, 10) {
		t.Error("ten must not be suppressed")
	}
}

func TestOutcomeSuppressed(t *testing.T) {
	for _, tc := range []struct {
		name                            string
		numerator, denominator, minimum int
		want                            bool
	}{
		{"zero in small cohort", 0, 9, 10, true},
		{"zero at cohort threshold", 0, 10, 10, false},
		{"all at cohort threshold", 10, 10, 10, false},
		{"small positive", 9, 30, 10, true},
		{"small complement", 21, 30, 10, true},
		{"both at threshold", 10, 20, 10, false},
		{"configured threshold", 7, 14, 7, false},
		{"invalid count", 31, 30, 10, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := OutcomeSuppressed(tc.numerator, tc.denominator, tc.minimum); got != tc.want {
				t.Errorf("suppressed = %t, want %t", got, tc.want)
			}
		})
	}
}
