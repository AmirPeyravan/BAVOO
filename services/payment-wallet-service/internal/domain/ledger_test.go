package domain_test

import (
	"testing"

	"github.com/bavoo/bavoo/services/payment-wallet-service/internal/domain"
)

func TestComputeCommission(t *testing.T) {
	comm, net := domain.ComputeCommission(2000)
	if comm != 300 || net != 1700 || comm+net != 2000 {
		t.Fatalf("unexpected split: comm=%d net=%d", comm, net)
	}
}
