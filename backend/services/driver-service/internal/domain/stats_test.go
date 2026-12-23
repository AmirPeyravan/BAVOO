package domain_test

import (
	"testing"

	"github.com/bavoo/bavoo/services/driver-service/internal/domain"
)

func TestComputeAcceptanceRate(t *testing.T) {
	if got := domain.ComputeAcceptanceRate(0, 0); got != 100.0 {
		t.Fatalf("expected 100.0 when no offers, got %v", got)
	}
	if got := domain.ComputeAcceptanceRate(9, 10); got != 90.0 {
		t.Fatalf("expected 90.0, got %v", got)
	}
}
