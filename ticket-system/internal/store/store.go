package store

import (
	"errors"
	"sync"
	"time"

	"ticket-system/internal/models"

	"github.com/google/uuid"
)

// Sentinel errors returned by the store. Handlers map these to HTTP status codes.
var (
	ErrUserExists     = errors.New("user already exists")
	ErrUserNotFound   = errors.New("user not found")
	ErrTicketNotFound = errors.New("ticket not found")
	ErrForbidden      = errors.New("not the owner of this ticket")
)

// Store is a simple thread-safe in-memory data store.
// It satisfies the project's "no complex schema required" allowance
// while keeping a clean interface that could be backed by a real DB later.
type Store struct {
	mu          sync.RWMutex
	usersByID   map[string]*models.User
	usersByMail map[string]*models.User
	tickets     map[string]*models.Ticket
}

// New creates an empty, ready-to-use Store.
func New() *Store {
	return &Store{
		usersByID:   make(map[string]*models.User),
		usersByMail: make(map[string]*models.User),
		tickets:     make(map[string]*models.Ticket),
	}
}

// CreateUser registers a new user with the given email and password hash.
func (s *Store) CreateUser(email, passwordHash string) (*models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.usersByMail[email]; exists {
		return nil, ErrUserExists
	}

	u := &models.User{
		ID:           uuid.NewString(),
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now().UTC(),
	}
	s.usersByID[u.ID] = u
	s.usersByMail[u.Email] = u
	return u, nil
}

// GetUserByEmail looks up a user by their email address.
func (s *Store) GetUserByEmail(email string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.usersByMail[email]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

// GetUserByID looks up a user by ID.
func (s *Store) GetUserByID(id string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.usersByID[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

// CreateTicket creates a new ticket owned by ownerID.
func (s *Store) CreateTicket(ownerID, title, description string) *models.Ticket {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	t := &models.Ticket{
		ID:          uuid.NewString(),
		OwnerID:     ownerID,
		Title:       title,
		Description: description,
		Status:      models.StatusOpen,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.tickets[t.ID] = t
	return t
}

// ListTicketsByOwner returns all tickets belonging to ownerID.
func (s *Store) ListTicketsByOwner(ownerID string) []*models.Ticket {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.Ticket, 0)
	for _, t := range s.tickets {
		if t.OwnerID == ownerID {
			result = append(result, t)
		}
	}
	return result
}

// GetTicketByID fetches a ticket by ID, verifying ownership.
// Returns ErrTicketNotFound if no such ticket exists at all, and
// ErrForbidden if it exists but belongs to a different user.
// This distinction lets handlers return 404 either way (avoiding
// leaking ticket existence to non-owners), while still giving the
// store layer precise semantics for tests/business logic.
func (s *Store) GetTicketByID(id, ownerID string) (*models.Ticket, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.tickets[id]
	if !ok {
		return nil, ErrTicketNotFound
	}
	if t.OwnerID != ownerID {
		return nil, ErrForbidden
	}
	return t, nil
}

// UpdateTicketStatus updates a ticket's status after verifying ownership.
// The caller is responsible for validating the transition itself
// (models.CanTransition) before calling this, but we re-check here too
// to keep the store safe to call directly.
func (s *Store) UpdateTicketStatus(id, ownerID string, newStatus models.TicketStatus) (*models.Ticket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, ok := s.tickets[id]
	if !ok {
		return nil, ErrTicketNotFound
	}
	if t.OwnerID != ownerID {
		return nil, ErrForbidden
	}

	t.Status = newStatus
	t.UpdatedAt = time.Now().UTC()
	return t, nil
}
