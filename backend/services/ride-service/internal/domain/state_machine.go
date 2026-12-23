package domain

import (
	"slices"
	"time"
)

const (
	StatusRequested      = "REQUESTED"
	StatusSearching      = "SEARCHING"
	StatusDriverAssigned = "DRIVER_ASSIGNED"
	StatusDriverArriving = "DRIVER_ARRIVING"
	StatusDriverArrived  = "DRIVER_ARRIVED"
	StatusInProgress     = "IN_PROGRESS"
	StatusCompleted      = "COMPLETED"
	StatusCancelled      = "CANCELLED"
	StatusNoDriverFound  = "NO_DRIVER_FOUND"
)

var allowedTransitions = map[string][]string{
	StatusRequested:      {StatusSearching, StatusCancelled},
	StatusSearching:      {StatusDriverAssigned, StatusNoDriverFound, StatusCancelled},
	StatusDriverAssigned: {StatusDriverArriving, StatusDriverArrived, StatusCancelled},
	StatusDriverArriving: {StatusDriverArrived, StatusCancelled},
	StatusDriverArrived:  {StatusInProgress, StatusCancelled},
	StatusInProgress:     {StatusCompleted, StatusCancelled},
	StatusCompleted:      {},
	StatusCancelled:      {},
	StatusNoDriverFound:  {},
}

func CanTransition(from, to string) bool {
	next, ok := allowedTransitions[from]
	if !ok {
		return false
	}
	return slices.Contains(next, to)
}

func CanRate(status string) bool {
	return status == StatusCompleted
}

func CanModifyDestination(status string) bool {
	return status == StatusDriverAssigned ||
		status == StatusDriverArriving ||
		status == StatusDriverArrived ||
		status == StatusInProgress
}

func ValidateScheduleTime(scheduledAt, now time.Time) bool {
	return scheduledAt.After(now.Add(15 * time.Minute))
}
