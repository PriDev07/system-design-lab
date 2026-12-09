package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

const heartbeatTimeout = 30 * time.Second

type UserHeartbeat struct {
	UserID   string    `json:"user_id"`
	LastSeen time.Time `json:"last_seen"`
}

type Store struct {
	mu    sync.RWMutex
	users map[string]time.Time
}

func newStore() *Store {
	return &Store{users: make(map[string]time.Time)}
}

func (s *Store) heartbeat(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[userID] = time.Now()
}

func (s *Store) isOnline(userID string) bool {
	s.mu.RLock()
	lastSeen, exists := s.users[userID]
	s.mu.RUnlock()
	return exists && time.Since(lastSeen) <= heartbeatTimeout
}

// This cleanup is optional for correctness because isOnline checks the timeout.
// It prevents old user IDs from accumulating in this in-memory example.
func (s *Store) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		cutoff := time.Now().Add(-heartbeatTimeout)
		s.mu.Lock()
		for userID, lastSeen := range s.users {
			if lastSeen.Before(cutoff) {
				delete(s.users, userID)
			}
		}
		s.mu.Unlock()
	}
}

func main() {
	store := newStore()
	go store.cleanupLoop()

	mux := http.NewServeMux()

	mux.HandleFunc("POST /heartbeat/{userID}", func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("userID")
		store.heartbeat(userID)
		writeJSON(w, map[string]string{"user_id": userID, "result": "heartbeat_received"})
	})

	mux.HandleFunc("GET /presence/{userID}", func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("userID")
		status := "offline"
		if store.isOnline(userID) {
			status = "online"
		}
		writeJSON(w, map[string]string{"user_id": userID, "status": status})
	})

	log.Println("Phase 2 listening on :8082")
	log.Fatal(http.ListenAndServe(":8082", mux))
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		http.Error(w, "could not encode response", http.StatusInternalServerError)
	}
}
