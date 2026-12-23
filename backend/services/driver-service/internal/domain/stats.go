package domain

func ComputeAcceptanceRate(accepted, totalOffered int) float64 {
	if totalOffered <= 0 {
		return 100.0
	}
	rate := (float64(accepted) / float64(totalOffered)) * 100.0
	if rate > 100.0 {
		return 100.0
	}
	return rate
}
