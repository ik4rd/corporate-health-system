package calccore

import (
	"reflect"
	"testing"
)

//go:fix inline
func ptr[T any](value T) *T {
	return new(value)
}

func fullInput() FindriscInput {
	return FindriscInput{
		Model:                      ModelFindrisc,
		ModelVersion:               FindriscModelVersion,
		AssessmentDate:             "2026-09-17",
		AgeYears:                   ptr(30),
		Sex:                        ptr("MALE"),
		BMI:                        ptr(22.0),
		WaistCm:                    ptr(80.0),
		PhysicalActivity30MinDaily: ptr(true),
		VegetablesFruitDaily:       ptr(true),
		HypertensionMedication:     ptr(false),
		PreviousHighGlucose:        ptr(false),
		FamilyHistoryDiabetes:      ptr("NONE"),
	}
}

func TestAgePointsBoundaries(t *testing.T) {
	for _, tc := range []struct {
		age, points int
	}{
		{18, 0}, {44, 0}, {45, 2}, {54, 2}, {55, 3}, {64, 3}, {65, 4}, {90, 4},
	} {
		if got := agePoints(tc.age); got != tc.points {
			t.Errorf("agePoints(%d) = %d, want %d", tc.age, got, tc.points)
		}
	}
}

func TestBMIPointsBoundaries(t *testing.T) {
	for _, tc := range []struct {
		bmi    float64
		points int
	}{
		{18.0, 0}, {24.99, 0}, {25.0, 1}, {30.0, 1}, {30.01, 3}, {45.0, 3},
	} {
		if got := bmiPoints(tc.bmi); got != tc.points {
			t.Errorf("bmiPoints(%v) = %d, want %d", tc.bmi, got, tc.points)
		}
	}
}

func TestWaistPointsBoundaries(t *testing.T) {
	for _, tc := range []struct {
		sex    string
		waist  float64
		points int
	}{
		{"MALE", 93.99, 0}, {"MALE", 94.0, 3}, {"MALE", 102.0, 3}, {"MALE", 102.01, 4},
		{"FEMALE", 79.99, 0}, {"FEMALE", 80.0, 3}, {"FEMALE", 88.0, 3}, {"FEMALE", 88.01, 4},
	} {
		if got := waistPoints(tc.waist, tc.sex); got != tc.points {
			t.Errorf("waistPoints(%v, %s) = %d, want %d", tc.waist, tc.sex, got, tc.points)
		}
	}
}

func TestRiskLevelForBoundaries(t *testing.T) {
	for _, tc := range []struct {
		score int
		level string
	}{
		{0, "LOW"}, {6, "LOW"}, {7, "SLIGHTLY_ELEVATED"}, {11, "SLIGHTLY_ELEVATED"},
		{12, "MODERATE"}, {14, "MODERATE"}, {15, "HIGH"}, {20, "HIGH"},
		{21, "VERY_HIGH"}, {26, "VERY_HIGH"},
	} {
		if got := RiskLevelFor(tc.score); got != tc.level {
			t.Errorf("RiskLevelFor(%d) = %s, want %s", tc.score, got, tc.level)
		}
	}
}

func TestBooleanAndFamilyFactors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*FindriscInput)
		points int
	}{
		{"low activity", func(input *FindriscInput) { input.PhysicalActivity30MinDaily = ptr(false) }, 2},
		{"no vegetables", func(input *FindriscInput) { input.VegetablesFruitDaily = ptr(false) }, 1},
		{"hypertension medication", func(input *FindriscInput) { input.HypertensionMedication = ptr(true) }, 2},
		{"previous high glucose", func(input *FindriscInput) { input.PreviousHighGlucose = ptr(true) }, 5},
		{"second degree family", func(input *FindriscInput) { input.FamilyHistoryDiabetes = ptr("SECOND_DEGREE") }, 3},
		{"first degree family", func(input *FindriscInput) { input.FamilyHistoryDiabetes = ptr("FIRST_DEGREE") }, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := fullInput()
			tc.mutate(&input)
			result, err := CalculateFindrisc(input)
			if err != nil {
				t.Fatal(err)
			}
			if result.Status != StatusCalculated || result.Score == nil || *result.Score != tc.points {
				t.Errorf("score = %v, want %d", result.Score, tc.points)
			}
		})
	}
}

func TestReferenceCalculationIs19High(t *testing.T) {
	input := fullInput()
	input.AgeYears = ptr(47)
	input.BMI = ptr(31.2)
	input.WaistCm = ptr(104.0)
	input.PhysicalActivity30MinDaily = ptr(false)
	input.VegetablesFruitDaily = ptr(false)
	input.HypertensionMedication = ptr(true)
	input.FamilyHistoryDiabetes = ptr("FIRST_DEGREE")
	result, err := CalculateFindrisc(input)
	if err != nil {
		t.Fatal(err)
	}
	if result.Score == nil || *result.Score != 19 {
		t.Errorf("score = %v, want 19", result.Score)
	}
	if result.RiskLevel == nil || *result.RiskLevel != "HIGH" {
		t.Errorf("level = %v, want HIGH", result.RiskLevel)
	}
	if result.DataCompleteness != 1.0 {
		t.Errorf("completeness = %v, want 1.0", result.DataCompleteness)
	}
	got := []string{}
	for _, factor := range result.Factors {
		got = append(got, factor.Code)
	}
	want := []string{"AGE", "BMI", "WAIST", "PHYSICAL_ACTIVITY", "VEGETABLES_FRUIT", "HYPERTENSION_MEDICATION", "PREVIOUS_HIGH_GLUCOSE", "FAMILY_HISTORY"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("factor codes = %v, want %v", got, want)
	}
}

func TestMissingWaistIsInsufficient(t *testing.T) {
	input := fullInput()
	input.WaistCm = nil
	result, err := CalculateFindrisc(input)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != StatusInsufficientData {
		t.Errorf("status = %s, want %s", result.Status, StatusInsufficientData)
	}
	if result.Score != nil || result.RiskLevel != nil {
		t.Errorf("score/level must be nil for incomplete data")
	}
	if !reflect.DeepEqual(result.MissingFields, []string{"waist_cm"}) {
		t.Errorf("missing = %v, want [waist_cm]", result.MissingFields)
	}
	if result.DataCompleteness != 8.0/9.0 {
		t.Errorf("completeness = %v, want %v", result.DataCompleteness, 8.0/9.0)
	}
}

func TestAllMissingFieldsAreReported(t *testing.T) {
	input := FindriscInput{AssessmentDate: "2026-09-17"}
	result, err := CalculateFindrisc(input)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != StatusInsufficientData {
		t.Errorf("status = %s", result.Status)
	}
	if result.DataCompleteness != 0.0 {
		t.Errorf("completeness = %v, want 0", result.DataCompleteness)
	}
	if len(result.MissingFields) != 9 {
		t.Errorf("missing fields = %d, want 9", len(result.MissingFields))
	}
}

func TestCalculationIsDeterministic(t *testing.T) {
	input := fullInput()
	input.AgeYears = ptr(52)
	input.BMI = ptr(29.0)
	first, err := CalculateFindrisc(input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := CalculateFindrisc(input)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Error("results differ for identical input")
	}
}

func TestInvalidValuesReturnError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*FindriscInput)
	}{
		{"bmi zero", func(input *FindriscInput) { input.BMI = ptr(0.0) }},
		{"bmi too large", func(input *FindriscInput) { input.BMI = ptr(100.0) }},
		{"age too large", func(input *FindriscInput) { input.AgeYears = ptr(130) }},
		{"waist too small", func(input *FindriscInput) { input.WaistCm = ptr(10.0) }},
		{"bad family history", func(input *FindriscInput) { input.FamilyHistoryDiabetes = ptr("COUSIN") }},
		{"bad sex", func(input *FindriscInput) { input.Sex = ptr("OTHER") }},
		{"missing assessment date", func(input *FindriscInput) { input.AssessmentDate = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := fullInput()
			tc.mutate(&input)
			if _, err := CalculateFindrisc(input); err == nil {
				t.Error("expected validation error")
			}
		})
	}
}

func TestFactorValuesMatchScoredInputs(t *testing.T) {
	for _, tc := range []struct {
		bmi, waist float64
		bmiScore   int
		waistScore int
	}{
		{24.999, 93.99, 0, 0},
		{30.001, 102.01, 3, 4},
	} {
		input := fullInput()
		input.BMI = &tc.bmi
		input.WaistCm = &tc.waist
		result, err := CalculateFindrisc(input)
		if err != nil {
			t.Fatal(err)
		}
		factors := map[string]FindriscFactor{}
		for _, factor := range result.Factors {
			factors[factor.Code] = factor
		}
		if factors["BMI"].Points != tc.bmiScore {
			t.Errorf("BMI points = %d, want %d", factors["BMI"].Points, tc.bmiScore)
		}
		if factors["WAIST"].Points != tc.waistScore {
			t.Errorf("WAIST points = %d, want %d", factors["WAIST"].Points, tc.waistScore)
		}
	}
}

func TestRecommendationsFollowResult(t *testing.T) {
	input := fullInput()
	result, err := CalculateFindrisc(input)
	if err != nil {
		t.Fatal(err)
	}
	if got := BuildRecommendations(result); len(got) != 1 || got[0].Code != "LOW_RISK" {
		t.Errorf("low risk recommendations = %v, want only LOW_RISK", got)
	}

	input.PhysicalActivity30MinDaily = ptr(false)
	input.VegetablesFruitDaily = ptr(false)
	input.BMI = ptr(28.0)
	input.WaistCm = ptr(100.0)
	result, err = CalculateFindrisc(input)
	if err != nil {
		t.Fatal(err)
	}
	got := BuildRecommendations(result)
	codes := map[string]bool{}
	for _, item := range got {
		codes[item.Code] = true
	}
	for _, code := range []string{"LOW_ACTIVITY", "HIGH_BMI", "LARGE_WAIST"} {
		if !codes[code] {
			t.Errorf("missing recommendation %s in %v", code, codes)
		}
	}
}

func TestLowRiskFallbackRequiresLowLevel(t *testing.T) {
	for _, level := range []string{"LOW", "SLIGHTLY_ELEVATED", "MODERATE"} {
		result := FindriscOutput{Status: StatusCalculated, RiskLevel: &level}
		items := BuildRecommendations(result)
		if got := len(items) == 1 && items[0].Code == "LOW_RISK"; got != (level == "LOW") {
			t.Errorf("level %s: unexpected recommendations %v", level, items)
		}
	}
}

func TestRecommendationsForMissingData(t *testing.T) {
	incomplete := FindriscInput{AssessmentDate: "2026-09-17"}
	result, err := CalculateFindrisc(incomplete)
	if err != nil {
		t.Fatal(err)
	}
	got := BuildRecommendations(result)
	if len(got) != 1 || got[0].Code != "MISSING_DATA" {
		t.Errorf("incomplete recommendations = %v, want only MISSING_DATA", got)
	}
}
