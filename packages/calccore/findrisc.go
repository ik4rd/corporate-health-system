package calccore

import (
	"encoding/json"
	"errors"
	"fmt"
)

const (
	ModelFindrisc        = "FINDRISC"
	FindriscModelVersion = "findrisc-v1"
	FindriscMaxScore     = 26

	StatusCalculated       = "CALCULATED"
	StatusInsufficientData = "INSUFFICIENT_DATA"
)

var FindriscRequiredFields = []string{
	"age_years",
	"sex",
	"bmi",
	"waist_cm",
	"physical_activity_30_min_daily",
	"vegetables_fruit_daily",
	"hypertension_medication",
	"previous_high_glucose",
	"family_history_diabetes",
}

type FindriscInput struct {
	Model                      string   `json:"model"`
	ModelVersion               string   `json:"model_version"`
	AssessmentDate             string   `json:"assessment_date"`
	AgeYears                   *int     `json:"age_years"`
	Sex                        *string  `json:"sex"`
	BMI                        *float64 `json:"bmi"`
	WaistCm                    *float64 `json:"waist_cm"`
	PhysicalActivity30MinDaily *bool    `json:"physical_activity_30_min_daily"`
	VegetablesFruitDaily       *bool    `json:"vegetables_fruit_daily"`
	HypertensionMedication     *bool    `json:"hypertension_medication"`
	PreviousHighGlucose        *bool    `json:"previous_high_glucose"`
	FamilyHistoryDiabetes      *string  `json:"family_history_diabetes"`
}

type FindriscFactor struct {
	Code       string          `json:"code"`
	LabelRU    string          `json:"label_ru"`
	Value      json.RawMessage `json:"value"`
	Points     int             `json:"points"`
	Modifiable bool            `json:"modifiable"`
	SortOrder  int             `json:"sort_order"`
}

type FindriscOutput struct {
	Model            string           `json:"model"`
	ModelVersion     string           `json:"model_version"`
	Status           string           `json:"status"`
	Score            *int             `json:"score"`
	RiskLevel        *string          `json:"risk_level"`
	RiskLevelText    *string          `json:"risk_level_text"`
	DataCompleteness float64          `json:"data_completeness"`
	MissingFields    []string         `json:"missing_fields"`
	Factors          []FindriscFactor `json:"factors"`
}

var (
	ErrInvalidSex            = errors.New("sex must be MALE or FEMALE")
	ErrInvalidFamilyHistory  = errors.New("family_history_diabetes must be NONE, SECOND_DEGREE or FIRST_DEGREE")
	ErrInvalidAge            = errors.New("age_years must be between 0 and 120")
	ErrInvalidBMI            = errors.New("bmi must be greater than 0 and at most 80")
	ErrInvalidWaist          = errors.New("waist_cm must be greater than 20 and at most 250")
	ErrInvalidAssessmentDate = errors.New("assessment_date must not be empty")
)

func CalculateFindrisc(input FindriscInput) (FindriscOutput, error) {
	if err := validateFindriscInput(input); err != nil {
		return FindriscOutput{}, err
	}

	missing := []string{}
	for _, name := range FindriscRequiredFields {
		if findriscFieldIsNil(input, name) {
			missing = append(missing, name)
		}
	}

	available := len(FindriscRequiredFields) - len(missing)

	output := FindriscOutput{
		Model:            ModelFindrisc,
		ModelVersion:     FindriscModelVersion,
		DataCompleteness: float64(available) / float64(len(FindriscRequiredFields)),
		MissingFields:    missing,
	}

	if len(missing) > 0 {
		output.Status = StatusInsufficientData
		return output, nil
	}

	age := *input.AgeYears
	bmi := *input.BMI
	waist := *input.WaistCm
	sex := *input.Sex
	familyHistory := *input.FamilyHistoryDiabetes

	factors := []FindriscFactor{
		findriscFactor("AGE", "Возраст", age, agePoints(age), false, 1),
		findriscFactor("BMI", "Индекс массы тела", bmi, bmiPoints(bmi), true, 2),
		findriscFactor("WAIST", "Окружность талии", waist, waistPoints(waist, sex), true, 3),
		findriscFactor("PHYSICAL_ACTIVITY", "Физическая активность 30 минут ежедневно",
			*input.PhysicalActivity30MinDaily, boolPoints(!*input.PhysicalActivity30MinDaily, 2), true, 4),
		findriscFactor("VEGETABLES_FRUIT", "Овощи и фрукты ежедневно",
			*input.VegetablesFruitDaily, boolPoints(!*input.VegetablesFruitDaily, 1), true, 5),
		findriscFactor("HYPERTENSION_MEDICATION", "Приём препаратов от повышенного давления",
			*input.HypertensionMedication, boolPoints(*input.HypertensionMedication, 2), false, 6),
		findriscFactor("PREVIOUS_HIGH_GLUCOSE", "Повышенная глюкоза в прошлом",
			*input.PreviousHighGlucose, boolPoints(*input.PreviousHighGlucose, 5), false, 7),
		findriscFactor("FAMILY_HISTORY", "Семейный анамнез диабета",
			familyHistory, familyHistoryPoints(familyHistory), false, 8),
	}

	score := 0
	for _, factor := range factors {
		score += factor.Points
	}

	level := RiskLevelFor(score)

	output.Status = StatusCalculated
	output.Score = &score
	output.RiskLevel = &level
	output.RiskLevelText = new(RiskLevelLabel(level))
	output.DataCompleteness = 1
	output.MissingFields = []string{}
	output.Factors = factors

	return output, nil
}

func validateFindriscInput(input FindriscInput) error {
	if input.AssessmentDate == "" {
		return ErrInvalidAssessmentDate
	}
	if input.AgeYears != nil && (*input.AgeYears < 0 || *input.AgeYears > 120) {
		return ErrInvalidAge
	}
	if input.Sex != nil && *input.Sex != "MALE" && *input.Sex != "FEMALE" {
		return ErrInvalidSex
	}
	if input.BMI != nil && (*input.BMI <= 0 || *input.BMI > 80) {
		return ErrInvalidBMI
	}
	if input.WaistCm != nil && (*input.WaistCm <= 20 || *input.WaistCm > 250) {
		return ErrInvalidWaist
	}
	if input.FamilyHistoryDiabetes != nil {
		switch *input.FamilyHistoryDiabetes {
		case "NONE", "SECOND_DEGREE", "FIRST_DEGREE":
		default:
			return ErrInvalidFamilyHistory
		}
	}

	return nil
}

func findriscFieldIsNil(input FindriscInput, name string) bool {
	switch name {
	case "age_years":
		return input.AgeYears == nil
	case "sex":
		return input.Sex == nil
	case "bmi":
		return input.BMI == nil
	case "waist_cm":
		return input.WaistCm == nil
	case "physical_activity_30_min_daily":
		return input.PhysicalActivity30MinDaily == nil
	case "vegetables_fruit_daily":
		return input.VegetablesFruitDaily == nil
	case "hypertension_medication":
		return input.HypertensionMedication == nil
	case "previous_high_glucose":
		return input.PreviousHighGlucose == nil
	case "family_history_diabetes":
		return input.FamilyHistoryDiabetes == nil
	default:
		panic(fmt.Sprintf("unknown findrisc field %q", name))
	}
}

func findriscFactor(code, label string, value any, points int, modifiable bool, order int) FindriscFactor {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Sprintf("marshal factor value %q: %v", code, err))
	}

	return FindriscFactor{
		Code:       code,
		LabelRU:    label,
		Value:      raw,
		Points:     points,
		Modifiable: modifiable,
		SortOrder:  order,
	}
}

func agePoints(age int) int {
	if age < 45 {
		return 0
	}
	if age <= 54 {
		return 2
	}
	if age <= 64 {
		return 3
	}

	return 4
}

func bmiPoints(bmi float64) int {
	if bmi < 25.0 {
		return 0
	}
	if bmi <= 30.0 {
		return 1
	}

	return 3
}

func waistPoints(waistCm float64, sex string) int {
	if sex == "MALE" {
		if waistCm < 94.0 {
			return 0
		}
		if waistCm <= 102.0 {
			return 3
		}
		return 4
	}

	if waistCm < 80.0 {
		return 0
	}
	if waistCm <= 88.0 {
		return 3
	}

	return 4
}

func familyHistoryPoints(value string) int {
	switch value {
	case "NONE":
		return 0
	case "SECOND_DEGREE":
		return 3
	default:
		return 5
	}
}

func boolPoints(condition bool, points int) int {
	if condition {
		return points
	}

	return 0
}

func stringPtr(value string) *string {
	return &value
}
