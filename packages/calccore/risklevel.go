package calccore

var RiskLevelCodes = []string{"LOW", "SLIGHTLY_ELEVATED", "MODERATE", "HIGH", "VERY_HIGH"}

var riskLevelLabels = map[string]string{
	"LOW":               "Низкий",
	"SLIGHTLY_ELEVATED": "Незначительно повышенный",
	"MODERATE":          "Умеренный",
	"HIGH":              "Высокий",
	"VERY_HIGH":         "Очень высокий",
}

func RiskLevelLabel(level string) string {
	if label, ok := riskLevelLabels[level]; ok {
		return label
	}

	return level
}

func RiskLevelFor(score int) string {
	switch {
	case score < 7:
		return "LOW"
	case score <= 11:
		return "SLIGHTLY_ELEVATED"
	case score <= 14:
		return "MODERATE"
	case score <= 20:
		return "HIGH"
	default:
		return "VERY_HIGH"
	}
}
