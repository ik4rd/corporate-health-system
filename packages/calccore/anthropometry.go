package calccore

import (
	"math"
	"time"
)

func AgeAt(birthDate, at time.Time) int {
	age := at.Year() - birthDate.Year()

	if at.Month() < birthDate.Month() || (at.Month() == birthDate.Month() && at.Day() < birthDate.Day()) {
		age--
	}

	return age
}

func BMI(heightCm, weightKg *float64) *float64 {
	if heightCm == nil || weightKg == nil || *heightCm <= 0 {
		return nil
	}

	heightHundredthsCm := math.Round(*heightCm * 100)
	weightHundredthsKg := math.Round(*weightKg * 100)

	value := (weightHundredthsKg * 1_000_000) / (heightHundredthsCm * heightHundredthsCm)

	return &value
}
