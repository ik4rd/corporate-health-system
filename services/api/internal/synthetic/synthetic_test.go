package synthetic

import (
	mathrand "math/rand"
	"testing"
	"time"
)

func TestGenerateStaysWithinDomainRanges(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	rng := mathrand.New(mathrand.NewSource(42))
	for _, tc := range []struct {
		sex string
		age int
	}{
		{"MALE", 23},
		{"FEMALE", 35},
		{"MALE", 66},
	} {
		data := Generate(tc.sex, tc.age, 30, rng, now)
		if data.HeightCm < 50 || data.HeightCm > 250 {
			t.Errorf("%s %d: height %.2f out of range", tc.sex, tc.age, data.HeightCm)
		}
		if data.WeightKg < 20 || data.WeightKg > 400 {
			t.Errorf("%s %d: weight %.2f out of range", tc.sex, tc.age, data.WeightKg)
		}
		if data.WaistCm < 30 || data.WaistCm > 250 {
			t.Errorf("%s %d: waist %.2f out of range", tc.sex, tc.age, data.WaistCm)
		}
		switch data.Survey.FamilyHistoryDiabetes {
		case "NONE", "SECOND_DEGREE", "FIRST_DEGREE":
		default:
			t.Errorf("unexpected family history %q", data.Survey.FamilyHistoryDiabetes)
		}
		if len(data.Wearables) != 30 {
			t.Fatalf("wearables = %d, want 30", len(data.Wearables))
		}
		for _, day := range data.Wearables {
			if day.Steps < 0 || day.Steps > 100000 || day.SleepMinutes < 0 || day.SleepMinutes > 1440 ||
				day.RestingHeartRate < 25 || day.RestingHeartRate > 240 || day.ActiveMinutes < 0 || day.ActiveMinutes > 1440 {
				t.Fatalf("wearable out of range: %+v", day)
			}
		}
		for _, item := range data.Observations {
			switch item.Type {
			case "SYSTOLIC_BP", "DIASTOLIC_BP", "FASTING_GLUCOSE", "TOTAL_CHOLESTEROL", "WEIGHT", "WAIST":
			default:
				t.Errorf("unexpected observation type %q", item.Type)
			}
			if item.ObservedAt.After(now) || item.ObservedAt.IsZero() {
				t.Errorf("unexpected observation time %v", item.ObservedAt)
			}
		}
	}
}

func TestBirthDateMatchesAge(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	rng := mathrand.New(mathrand.NewSource(7))
	for _, age := range []int{18, 30, 47, 67} {
		birth, err := time.Parse("2006-01-02", BirthDateForAge(age, now, rng))
		if err != nil {
			t.Fatal(err)
		}
		computed := now.Year() - birth.Year()
		if now.Month() < birth.Month() || (now.Month() == birth.Month() && now.Day() < birth.Day()) {
			computed--
		}
		if computed != age {
			t.Errorf("age = %d, want %d (birth %s)", computed, age, birth.Format("2006-01-02"))
		}
	}
}

func TestNewIDIsUnique(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		id := NewID()
		if len(id) != 36 || seen[id] {
			t.Fatalf("invalid or duplicate id %q", id)
		}
		seen[id] = true
	}
}
