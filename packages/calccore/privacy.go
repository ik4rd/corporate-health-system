package calccore

import "fmt"

type Suppression struct {
	Suppressed bool   `json:"suppressed"`
	CohortSize string `json:"cohort_size_bucket,omitempty"`
	Message    string `json:"message,omitempty"`
}

func EvaluateCohort(size, minimum int) Suppression {
	if size < minimum {
		return Suppression{
			Suppressed: true,
			CohortSize: fmt.Sprintf("<%d", minimum),
			Message:    "Недостаточно данных для отображения.",
		}
	}

	return Suppression{CohortSize: fmt.Sprintf(">=%d", minimum)}
}

func CountSuppressed(count, minimum int) bool {
	return count < 0 || (count > 0 && count < minimum)
}

func OutcomeSuppressed(numerator, denominator, minimum int) bool {
	return denominator < minimum || numerator > denominator ||
		CountSuppressed(numerator, minimum) || CountSuppressed(denominator-numerator, minimum)
}
