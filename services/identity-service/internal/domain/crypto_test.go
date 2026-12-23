package domain_test

import (
	"testing"

	"github.com/bavoo/bavoo/services/identity-service/internal/domain"
)

func TestValidatePhoneE164(t *testing.T) {
	if !domain.ValidatePhoneE164("+15550101001") {
		t.Fatal("expected valid E.164 phone")
	}
	if domain.ValidatePhoneE164("09123456789") {
		t.Fatal("expected invalid phone without +")
	}
	if domain.ValidatePhoneE164("+012345") {
		t.Fatal("expected invalid phone starting with +0")
	}
}

func TestHashAndSignToken(t *testing.T) {
	km, err := domain.NewKeyManager()
	if err != nil {
		t.Fatalf("new key manager: %v", err)
	}
	tok, err := km.SignAccessToken("acc-1", "sess-1", []string{"passenger"}, []string{"ride:request"}, 900_000_000_000)
	if err != nil || tok == "" {
		t.Fatalf("sign token failed: %v", err)
	}
	if domain.HashSecret("123456") == "123456" {
		t.Fatal("hash must not equal plaintext")
	}
}
