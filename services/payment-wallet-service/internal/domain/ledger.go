package domain

// ComputeCommission calculates a 15% platform commission using integer minor units.
func ComputeCommission(grossMinor int64) (commissionMinor int64, netDriverMinor int64) {
	if grossMinor <= 0 {
		return 0, 0
	}
	commissionMinor = (grossMinor * 15) / 100
	netDriverMinor = grossMinor - commissionMinor
	return commissionMinor, netDriverMinor
}
