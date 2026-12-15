package calccore

type Recommendation struct {
	Code     string
	TitleRU  string
	BodyRU   string
	Priority string
}

func BuildRecommendations(result FindriscOutput) []Recommendation {
	items := []Recommendation{}
	add := func(code, title, body, priority string) {
		items = append(items, Recommendation{Code: code, TitleRU: title, BodyRU: body, Priority: priority})
	}

	if result.Status == StatusInsufficientData {
		add(
			"MISSING_DATA",
			"Дополните данные для оценки риска",
			"Заполните анкету и добавьте недостающие измерения. Без полного набора данных итоговый балл FINDRISC не рассчитывается.",
			"MEDIUM",
		)
		return items
	}

	points := map[string]int{}
	for _, factor := range result.Factors {
		points[factor.Code] = factor.Points
	}

	if points["PHYSICAL_ACTIVITY"] > 0 {
		add(
			"LOW_ACTIVITY",
			"Больше ежедневной активности",
			"Добавьте в день не меньше 30 минут движения — ходьбу, подъём по лестнице или лёгкую зарядку.",
			"MEDIUM",
		)
	}
	if points["BMI"] > 0 {
		add(
			"HIGH_BMI",
			"Масса тела и питание",
			"Сфокусируйтесь на регулярном питании и постепенном снижении массы тела.",
			"MEDIUM",
		)
	}
	if points["WAIST"] > 0 {
		add(
			"LARGE_WAIST",
			"Окружность талии",
			"Следите за окружностью талии и сочетайте движение с изменениями в питании.",
			"MEDIUM",
		)
	}

	if result.RiskLevel != nil && (*result.RiskLevel == "HIGH" || *result.RiskLevel == "VERY_HIGH") {
		add(
			"HIGH_FINDRISC",
			"Повышенный риск по FINDRISC",
			"Запишитесь на профилактический осмотр и сдайте базовые анализы.",
			"HIGH",
		)
	}

	if len(items) == 0 && result.RiskLevel != nil && *result.RiskLevel == "LOW" {
		add(
			"LOW_RISK",
			"Риск низкий",
			"Сохраняйте текущий уровень активности и питания. Повторяйте оценку раз в год.",
			"LOW",
		)
	}

	return items
}
