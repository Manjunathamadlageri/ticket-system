package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"ticket-system/internal/middleware"
	"ticket-system/internal/models"
	"ticket-system/internal/store"
)

// TicketHandler holds dependencies for ticket-related endpoints.
type TicketHandler struct {
	Store *store.Store
}

func NewTicketHandler(s *store.Store) *TicketHandler {
	return &TicketHandler{Store: s}
}

type createTicketRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// CreateTicket handles POST /tickets.
func (h *TicketHandler) CreateTicket(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}

	ticket := h.Store.CreateTicket(userID, title, req.Description)
	writeJSON(w, http.StatusCreated, ticket)
}

// ListTickets handles GET /tickets. Returns only tickets owned by the caller.
func (h *TicketHandler) ListTickets(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	tickets := h.Store.ListTicketsByOwner(userID)
	writeJSON(w, http.StatusOK, tickets)
}

// GetTicket handles GET /tickets/{id}. Returns 404 for tickets that don't
// exist OR that exist but belong to another user, so ownership isn't leaked.
func (h *TicketHandler) GetTicket(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id := r.PathValue("id")
	ticket, err := h.Store.GetTicketByID(id, userID)
	if err != nil {
		writeError(w, http.StatusNotFound, "ticket not found")
		return
	}

	writeJSON(w, http.StatusOK, ticket)
}

type updateStatusRequest struct {
	Status string `json:"status"`
}

// UpdateTicketStatus handles PATCH /tickets/{id}/status.
func (h *TicketHandler) UpdateTicketStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id := r.PathValue("id")

	var req updateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	newStatus := models.TicketStatus(strings.TrimSpace(req.Status))
	if !models.IsValidStatus(newStatus) {
		writeError(w, http.StatusBadRequest, "status must be one of: open, in_progress, closed")
		return
	}

	// Fetch first to check ownership and current status before mutating.
	existing, err := h.Store.GetTicketByID(id, userID)
	if err != nil {
		// Whether missing or owned by someone else, respond 404 to avoid
		// leaking ticket existence to non-owners.
		writeError(w, http.StatusNotFound, "ticket not found")
		return
	}

	if existing.Status == newStatus {
		writeError(w, http.StatusBadRequest, "ticket is already in this status")
		return
	}

	if !models.CanTransition(existing.Status, newStatus) {
		writeError(w, http.StatusBadRequest, "invalid status transition: "+string(existing.Status)+" -> "+string(newStatus))
		return
	}

	updated, err := h.Store.UpdateTicketStatus(id, userID, newStatus)
	if err != nil {
		writeError(w, http.StatusNotFound, "ticket not found")
		return
	}

	writeJSON(w, http.StatusOK, updated)
}
