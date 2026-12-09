package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
)

type Presence struct {
	UserID string `json:"user_id"`
	Status string `json:"status"`
}

type Store struct {
	mu    sync.RWMutex
	users map[string]string
}

func newStore() *Store {
	return &Store{users: make(map[string]string)}
}

func (s *Store) set(userID, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if status == "offline" {
		delete(s.users, userID)
		return
	}
	s.users[userID] = status
}

func (s *Store) get(userID string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	status, ok := s.users[userID]
	if !ok {
		return "offline"
	}
	return status
}

func main() {
	store := newStore()
	mux := http.NewServeMux()

	mux.HandleFunc("POST /online/{userID}", func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("userID")
		store.set(userID, "online")
		writeJSON(w, Presence{UserID: userID, Status: "online"})
	})

	mux.HandleFunc("POST /offline/{userID}", func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("userID")
		store.set(userID, "offline")
		writeJSON(w, Presence{UserID: userID, Status: "offline"})
	})

	mux.HandleFunc("GET /presence/{userID}", func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("userID")
		writeJSON(w, Presence{UserID: userID, Status: store.get(userID)})
	})

	log.Println("Phase 1 listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", mux))
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		http.Error(w, "could not encode response", http.StatusInternalServerError)
	}
}
