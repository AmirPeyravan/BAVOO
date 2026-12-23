package domain_test

import (
	"testing"

	"github.com/bavoo/bavoo/services/pricing-service/internal/domain"
)

func TestCalculateFare(t *testing.T) {
	rule := domain.FareRule{
		Currency:         "USD",
		BaseFareMinor:    300,
		PerKmMinor:       150,
		PerMinMinor:      30,
		MinimumFareMinor: 700,
		ServiceFeeMinor:  100,
	}

	// Short trip hits minimum fare
	totalShort, _ := domain.CalculateFare(rule, 500, 60)
	if totalShort != 700 {
		t.Fatalf("expected minimum fare 700, got %d", totalShort)
	}

	// 10 km, 20 min = 300 + 1500 + 600 + 100 = 2500
	totalLong, _ := domain.CalculateFare(rule, 10000, 1200)
	if totalLong != 2500 {
		t.Fatalf("expected 2500, got %d", totalLong)
	}
}
