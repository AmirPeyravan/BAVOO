package domain_test

import (
	"testing"

	"github.com/bavoo/bavoo/services/ride-service/internal/domain"
)

func TestRideStateMachine(t *testing.T) {
	if !domain.CanTransition(domain.StatusSearching, domain.StatusDriverAssigned) {
		t.Fatal("expected SEARCHING -> DRIVER_ASSIGNED to be valid")
	}
	if !domain.CanTransition(domain.StatusDriverArrived, domain.StatusInProgress) {
		t.Fatal("expected DRIVER_ARRIVED -> IN_PROGRESS to be valid")
	}
	if !domain.CanTransition(domain.StatusInProgress, domain.StatusCompleted) {
		t.Fatal("expected IN_PROGRESS -> COMPLETED to be valid")
	}
	if domain.CanTransition(domain.StatusCompleted, domain.StatusCancelled) {
		t.Fatal("COMPLETED must be terminal")
	}
	if domain.CanTransition(domain.StatusSearching, domain.StatusCompleted) {
		t.Fatal("cannot jump directly from SEARCHING to COMPLETED")
	}
}
