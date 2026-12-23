package domain_test

import (
	"testing"

	"github.com/bavoo/bavoo/services/passenger-service/internal/domain"
)

func TestValidateContactPhone(t *testing.T) {
	if !domain.ValidateContactPhone("+989123456789") {
		t.Fatal("expected valid Iranian E.164 phone")
	}
	if domain.ValidateContactPhone("09123456789") {
		t.Fatal("expected invalid non-E.164 phone")
	}
}
