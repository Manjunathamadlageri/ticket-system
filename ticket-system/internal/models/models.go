package models

import "time"

// TicketStatus represents the allowed states of a ticket.
type TicketStatus string

const (
	StatusOpen       TicketStatus = "open"
	StatusInProgress TicketStatus = "in_progress"
	StatusClosed     TicketStatus = "closed"
)

// validNextStatus defines the allowed forward-only transitions.
// open -> in_progress -> closed. A closed ticket cannot move anywhere.
var validNextStatus = map[TicketStatus]map[TicketStatus]bool{
	StatusOpen: {
		StatusInProgress: true,
	},
	StatusInProgress: {
		StatusClosed: true,
	},
	StatusClosed: {
		// no valid transitions out of closed
	},
}

// IsValidStatus reports whether s is one of the supported ticket statuses.
func IsValidStatus(s TicketStatus) bool {
	switch s {
	case StatusOpen, StatusInProgress, StatusClosed:
		return true
	default:
		return false
	}
}

// CanTransition reports whether moving from `from` to `to` is allowed
// under the required status flow (open -> in_progress -> closed, no reopening).
func CanTransition(from, to TicketStatus) bool {
	if from == to {
		// Not a transition; treated as invalid (no-op update) by callers.
		return false
	}
	allowed, ok := validNextStatus[from]
	if !ok {
		return false
	}
	return allowed[to]
}

// User represents a registered account.
type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // never serialized
	CreatedAt    time.Time `json:"created_at"`
}

// Ticket represents a support ticket owned by a single user.
type Ticket struct {
	ID          string       `json:"id"`
	OwnerID     string       `json:"owner_id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Status      TicketStatus `json:"status"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}
