package domain

type FareRule struct {
	Currency         string `json:"currency"`
	BaseFareMinor    int64  `json:"base_fare_minor"`
	PerKmMinor       int64  `json:"per_km_minor"`
	PerMinMinor      int64  `json:"per_min_minor"`
	MinimumFareMinor int64  `json:"minimum_fare_minor"`
	ServiceFeeMinor  int64  `json:"service_fee_minor"`
}

type QuoteItem struct {
	Code        string `json:"item_code"`
	Label       string `json:"label"`
	AmountMinor int64  `json:"amount_minor"`
}

// CalculateFare computes a deterministic integer minor-unit fare breakdown.
func CalculateFare(rule FareRule, distanceMeters, durationSeconds int) (int64, []QuoteItem) {
	distanceFare := (int64(distanceMeters) * rule.PerKmMinor) / 1000
	timeFare := (int64(durationSeconds) * rule.PerMinMinor) / 60

	items := []QuoteItem{
		{Code: "BASE_FARE", Label: "Base fare", AmountMinor: rule.BaseFareMinor},
		{Code: "DISTANCE_FARE", Label: "Distance fare", AmountMinor: distanceFare},
		{Code: "TIME_FARE", Label: "Time fare", AmountMinor: timeFare},
		{Code: "SERVICE_FEE", Label: "Platform service fee", AmountMinor: rule.ServiceFeeMinor},
	}

	subtotal := rule.BaseFareMinor + distanceFare + timeFare + rule.ServiceFeeMinor
	if subtotal < rule.MinimumFareMinor {
		adj := rule.MinimumFareMinor - subtotal
		items = append(items, QuoteItem{Code: "MIN_FARE_ADJ", Label: "Minimum fare adjustment", AmountMinor: adj})
		subtotal = rule.MinimumFareMinor
	}
	return subtotal, items
}

// ApplyPromo applies a PERCENT or FIXED discount in integer minor units, floored at 0.
func ApplyPromo(totalMinor int64, discountType string, discountValue int64) (finalMinor int64, discountMinor int64) {
	if totalMinor <= 0 || discountValue <= 0 {
		return totalMinor, 0
	}
	switch discountType {
	case "PERCENT":
		if discountValue > 100 {
			discountValue = 100
		}
		discountMinor = (totalMinor * discountValue) / 100
	case "FIXED":
		discountMinor = discountValue
		if discountMinor > totalMinor {
			discountMinor = totalMinor
		}
	default:
		return totalMinor, 0
	}
	return totalMinor - discountMinor, discountMinor
}
