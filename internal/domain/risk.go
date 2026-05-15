package domain

func RiskLevel(score int) string {
	switch {
	case score <= 30:
		return "low"
	case score <= 60:
		return "medium"
	case score <= 80:
		return "high"
	default:
		return "critical"
	}
}
