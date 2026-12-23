package domain_test

import (
	"testing"
	"time"

	"github.com/bavoo/bavoo/services/ride-service/internal/domain"
)

func TestRideStateMachine(t *testing.T) {
	tests := []struct {
		name string
		from string
		to   string
		want bool
	}{
		{"searching_to_assigned", domain.StatusSearching, domain.StatusDriverAssigned, true},
		{"arrived_to_in_progress", domain.StatusDriverArrived, domain.StatusInProgress, true},
		{"in_progress_to_completed", domain.StatusInProgress, domain.StatusCompleted, true},
		{"completed_is_terminal", domain.StatusCompleted, domain.StatusCancelled, false},
		{"searching_cannot_skip_to_completed", domain.StatusSearching, domain.StatusCompleted, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := domain.CanTransition(tc.from, tc.to); got != tc.want {
				t.Fatalf("CanTransition(%s, %s) = %v, want %v", tc.from, tc.to, got, tc.want)
			}
		})
	}
}

func TestRideCapabilities(t *testing.T) {
	if !domain.CanRate(domain.StatusCompleted) || domain.CanRate(domain.StatusInProgress) {
		t.Fatal("rating must only be allowed on COMPLETED rides")
	}
	if !domain.CanModifyDestination(domain.StatusInProgress) || domain.CanModifyDestination(domain.StatusCompleted) {
		t.Fatal("destination modification allowed only on active assigned/in-progress rides")
	}
	now := time.Now().UTC()
	if !domain.ValidateScheduleTime(now.Add(30*time.Minute), now) {
		t.Fatal("expected +30m schedule to be valid")
	}
	if domain.ValidateScheduleTime(now.Add(5*time.Minute), now) {
		t.Fatal("expected +5m schedule to be rejected (<15m lead time)")
	}
}
