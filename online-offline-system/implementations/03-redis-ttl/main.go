package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

const heartbeatTTL = 30 * time.Second

type Server struct {
	redis *redis.Client
}

func (s *Server) heartbeat(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userID")
	err := s.redis.Set(r.Context(), "presence:"+userID, "online", heartbeatTTL).Err()
	if err != nil {
		http.Error(w, "Redis operation failed", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, map[string]string{"user_id": userID, "result": "heartbeat_received"})
}

func (s *Server) presence(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userID")
	count, err := s.redis.Exists(r.Context(), "presence:"+userID).Result()
	if err != nil {
		http.Error(w, "Redis operation failed", http.StatusServiceUnavailable)
		return
	}

	status := "offline"
	if count > 0 {
		status = "online"
	}
	writeJSON(w, map[string]string{"user_id": userID, "status": status})
}

func main() {
	client := redis.NewClient(&redis.Options{
		Addr:         "localhost:6379",
		PoolSize:     10,
		MinIdleConns: 2,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatal("Redis is not reachable: ", err)
	}
	defer client.Close()

	server := &Server{redis: client}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /heartbeat/{userID}", server.heartbeat)
	mux.HandleFunc("GET /presence/{userID}", server.presence)

	log.Println("Phase 3 listening on :8083")
	log.Fatal(http.ListenAndServe(":8083", mux))
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		http.Error(w, "could not encode response", http.StatusInternalServerError)
	}
}
