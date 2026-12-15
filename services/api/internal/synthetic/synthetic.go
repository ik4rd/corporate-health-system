package synthetic

import (
	cryptorand "crypto/rand"
	"fmt"
	"math"
	mathrand "math/rand"
	"time"
)

var DefaultDepartments = []string{
	"ИТ",
	"Продажи",
	"Финансы",
	"Маркетинг",
	"Операционный блок",
	"Администрация",
}

type Survey struct {
	PhysicalActivity30Min  bool
	VegetablesFruitDaily   bool
	HypertensionMedication bool
	PreviousHighGlucose    bool
	FamilyHistoryDiabetes  string
	Smoking                bool
}

type WearableDay struct {
	Date             string
	Steps            int
	SleepMinutes     int
	RestingHeartRate int
	ActiveMinutes    int
}

type Observation struct {
	Type       string
	Value      float64
	Unit       string
	ObservedAt time.Time
	Source     string
}

type Generated struct {
	HeightCm     float64
	WeightKg     float64
	WaistCm      float64
	Survey       Survey
	Wearables    []WearableDay
	Observations []Observation
}

func NewID() string {
	var raw [16]byte
	if _, err := cryptorand.Read(raw[:]); err != nil {
		now := time.Now().UnixNano()
		for i := range raw {
			raw[i] = byte(now >> (i * 3))
		}
	}

	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:16])
}

func clamp(value, low, high float64) float64 {
	return math.Max(low, math.Min(high, value))
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}

func round4(value float64) float64 {
	return math.Round(value*10000) / 10000
}

func BirthDateForAge(age int, now time.Time, rng *mathrand.Rand) string {
	month := time.Month(1 + rng.Intn(12))
	day := 1 + rng.Intn(28)
	year := now.Year() - age

	if now.Month() < month || (now.Month() == month && now.Day() < day) {
		year--
	}

	return fmt.Sprintf("%04d-%02d-%02d", year, int(month), day)
}

func measurements(sex string, age int, rng *mathrand.Rand) (height, weight, waist, bmi float64) {
	bmiBase := 26.6 + float64(age-40)*0.04

	if sex == "MALE" {
		bmiBase += 0.5
		height = clamp(rng.NormFloat64()*7+176, 155, 205)
	} else {
		height = clamp(rng.NormFloat64()*6+164, 145, 190)
	}

	bmi = clamp(bmiBase+rng.NormFloat64()*4.2, 17.5, 45)
	height = round2(height)
	weight = round2(clamp(bmi*(height/100)*(height/100), 42, 180))
	actualBMI := weight / ((height / 100) * (height / 100))

	if sex == "MALE" {
		waist = 58 + actualBMI*1.5
	} else {
		waist = 53 + actualBMI*1.42
	}

	waist = round2(clamp(waist+rng.NormFloat64()*4, 55, 150))

	return height, weight, waist, actualBMI
}

func surveyFor(age int, bmi float64, rng *mathrand.Rand) Survey {
	activeProbability := clamp(0.60-math.Max(0, bmi-25)*0.02-math.Max(0, float64(age-40))*0.002, 0.18, 0.85)
	vegetableProbability := clamp(0.55-math.Max(0, bmi-25)*0.012-math.Max(0, float64(age-45))*0.0015, 0.25, 0.85)

	familyRoll := rng.Float64()
	familyHistory := "NONE"
	if familyRoll < 0.18 {
		familyHistory = "FIRST_DEGREE"
	} else if familyRoll < 0.30 {
		familyHistory = "SECOND_DEGREE"
	}

	hypertensionProbability := clamp(0.08+float64(age-30)*0.006+math.Max(0, bmi-25)*0.02, 0, 0.6)
	glucoseProbability := clamp(0.04+float64(age-35)*0.004+math.Max(0, bmi-25)*0.012, 0, 0.5)

	return Survey{
		PhysicalActivity30Min:  rng.Float64() < activeProbability,
		VegetablesFruitDaily:   rng.Float64() < vegetableProbability,
		HypertensionMedication: rng.Float64() < hypertensionProbability,
		PreviousHighGlucose:    rng.Float64() < glucoseProbability,
		FamilyHistoryDiabetes:  familyHistory,
		Smoking:                rng.Float64() < 0.18,
	}
}

func wearablesFor(days int, age int, bmi float64, active bool, rng *mathrand.Rand, now time.Time) []WearableDay {
	items := make([]WearableDay, 0, days)
	for offset := range days {
		day := now.AddDate(0, 0, -offset).UTC()
		baseSteps := 7800 - math.Max(0, bmi-24)*140 - math.Max(0, float64(age-35))*25

		if active {
			baseSteps += 2400
		}
		if day.Weekday() >= time.Saturday {
			baseSteps *= 0.72
		}

		steps := int(clamp(math.Round(baseSteps+rng.NormFloat64()*1700), 500, 30000))
		sleep := int(clamp(math.Round(430-math.Max(0, bmi-25)*6-math.Max(0, float64(age-40))*2+rng.NormFloat64()*32), 180, 720))
		heart := int(clamp(math.Round(58+math.Max(0, bmi-25)*0.8+math.Max(0, float64(age-40))*0.25+rng.NormFloat64()*4), 40, 120))
		activeMinutes := int(clamp(math.Round(float64(steps)/180+rng.NormFloat64()*9), 0, 1440))

		items = append(items, WearableDay{
			Date:             day.Format("2006-01-02"),
			Steps:            steps,
			SleepMinutes:     sleep,
			RestingHeartRate: heart,
			ActiveMinutes:    activeMinutes,
		})
	}

	return items
}

func observationsFor(age int, bmi, weight, waist float64, rng *mathrand.Rand, now time.Time) []Observation {
	items := make([]Observation, 0, 6)
	dayAgo := func(maxDays int) time.Time {
		return now.AddDate(0, 0, -1-rng.Intn(maxDays)).UTC()
	}

	if rng.Float64() < 0.55 {
		day := dayAgo(140)
		systolic := clamp(108+float64(age)*0.42+math.Max(0, bmi-24)*0.95+rng.NormFloat64()*7, 85, 210)
		diastolic := clamp(68+float64(age)*0.22+math.Max(0, bmi-24)*0.45+rng.NormFloat64()*5, 50, 130)
		items = append(items,
			Observation{Type: "SYSTOLIC_BP", Value: round4(systolic), Unit: "mmHg", ObservedAt: day, Source: "SYNTHETIC_MEDICAL_RECORD"},
			Observation{Type: "DIASTOLIC_BP", Value: round4(diastolic), Unit: "mmHg", ObservedAt: day, Source: "SYNTHETIC_MEDICAL_RECORD"},
		)
	}
	if rng.Float64() < 0.30 {
		glucose := clamp(4.45+math.Max(0, bmi-24)*0.055+math.Max(0, float64(age-35))*0.012+rng.NormFloat64()*0.35, 3, 15)
		items = append(items, Observation{Type: "FASTING_GLUCOSE", Value: round4(glucose), Unit: "mmol/L", ObservedAt: dayAgo(140), Source: "SYNTHETIC_LAB"})
	}
	if rng.Float64() < 0.35 {
		cholesterol := clamp(4.15+float64(age)*0.014+math.Max(0, bmi-24)*0.035+rng.NormFloat64()*0.45, 2.5, 10)
		items = append(items, Observation{Type: "TOTAL_CHOLESTEROL", Value: round4(cholesterol), Unit: "mmol/L", ObservedAt: dayAgo(180), Source: "SYNTHETIC_LAB"})
	}
	if rng.Float64() < 0.30 {
		day := dayAgo(180)
		items = append(items,
			Observation{Type: "WEIGHT", Value: round4(weight), Unit: "kg", ObservedAt: day, Source: "SURVEY"},
			Observation{Type: "WAIST", Value: round4(waist), Unit: "cm", ObservedAt: day, Source: "SURVEY"},
		)
	}

	return items
}

func Generate(sex string, age int, wearableDays int, rng *mathrand.Rand, now time.Time) Generated {
	height, weight, waist, bmi := measurements(sex, age, rng)
	survey := surveyFor(age, bmi, rng)

	return Generated{
		HeightCm:     height,
		WeightKg:     weight,
		WaistCm:      waist,
		Survey:       survey,
		Wearables:    wearablesFor(wearableDays, age, bmi, survey.PhysicalActivity30Min, rng, now),
		Observations: observationsFor(age, bmi, weight, waist, rng, now),
	}
}
