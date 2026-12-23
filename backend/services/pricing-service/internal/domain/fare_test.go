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

	tests := []struct {
		name     string
		distM    int
		durS     int
		wantAmt  int64
	}{
		{"minimum_fare_floor", 500, 60, 700},
		{"standard_10km_20min", 10000, 1200, 2500},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := domain.CalculateFare(rule, tc.distM, tc.durS)
			if got != tc.wantAmt {
				t.Fatalf("got %d, want %d", got, tc.wantAmt)
			}
		})
	}
}

func TestApplyPromo(t *testing.T) {
	tests := []struct {
		name     string
		total    int64
		dType    string
		dVal     int64
		wantFin  int64
		wantDisc int64
	}{
		{"percent_20", 2500, "PERCENT", 20, 2000, 500},
		{"fixed_400", 2500, "FIXED", 400, 2100, 400},
		{"fixed_exceeds_total", 500, "FIXED", 900, 0, 500},
		{"unknown_type", 1000, "INVALID", 10, 1000, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fin, disc := domain.ApplyPromo(tc.total, tc.dType, tc.dVal)
			if fin != tc.wantFin || disc != tc.wantDisc {
				t.Fatalf("got (%d, %d), want (%d, %d)", fin, disc, tc.wantFin, tc.wantDisc)
			}
		})
	}
}
