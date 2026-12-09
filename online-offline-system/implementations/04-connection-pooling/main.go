package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type Server struct {
	store *Store
}

func (s *Server) heartbeat(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userID")
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	if err := s.store.Touch(ctx, userID); err != nil {
		http.Error(w, "database operation failed", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, map[string]string{"user_id": userID, "result": "heartbeat_received"})
}

func (s *Server) presence(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userID")
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	online, err := s.store.IsOnline(ctx, userID, 30*time.Second)
	if err != nil {
		http.Error(w, "database operation failed", http.StatusServiceUnavailable)
		return
	}
	status := "offline"
	if online {
		status = "online"
	}
	writeJSON(w, map[string]string{"user_id": userID, "status": status})
}

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("set DATABASE_URL before starting the server")
	}

	store, err := NewStore(dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	server := &Server{store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /heartbeat/{userID}", server.heartbeat)
	mux.HandleFunc("GET /presence/{userID}", server.presence)

	log.Println("Phase 4 listening on :8084")
	log.Fatal(http.ListenAndServe(":8084", mux))
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		http.Error(w, "could not encode response", http.StatusInternalServerError)
	}
}
