package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"ticket-system/internal/handlers"
	"ticket-system/internal/middleware"
	"ticket-system/internal/store"
)

func main() {
	s := store.New()

	authHandler := handlers.NewAuthHandler(s)
	ticketHandler := handlers.NewTicketHandler(s)

	mux := http.NewServeMux()

	// Public routes.
	mux.HandleFunc("GET /health", handlers.Health)
	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)

	// Protected routes (wrapped individually so /health and /auth/* stay public).
	mux.Handle("POST /tickets", middleware.RequireAuth(http.HandlerFunc(ticketHandler.CreateTicket)))
	mux.Handle("GET /tickets", middleware.RequireAuth(http.HandlerFunc(ticketHandler.ListTickets)))
	mux.Handle("GET /tickets/{id}", middleware.RequireAuth(http.HandlerFunc(ticketHandler.GetTicket)))
	mux.Handle("PATCH /tickets/{id}/status", middleware.RequireAuth(http.HandlerFunc(ticketHandler.UpdateTicketStatus)))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      requestLogger(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("ticket-system listening on port %s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

// requestLogger is a minimal request logging middleware.
func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
