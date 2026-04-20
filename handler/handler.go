package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"rate-limited-api/ratelimiter"
	"rate-limited-api/store"
)

type requestBody struct {
	UserID  string          `json:"user_id"`
	Payload json.RawMessage `json:"payload"`
}

// Request handles POST /request with rate limiting.
func Request(s *store.Store, rl *ratelimiter.RateLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body requestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}

		if body.UserID == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "user_id is required"})
			return
		}

		allowed, retryAfter := rl.Allow(body.UserID)
		if !allowed {
			s.RecordRejected(body.UserID)
			w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfter))
			writeJSON(w, http.StatusTooManyRequests, map[string]string{
				"error": "rate limit exceeded",
			})
			return
		}

		s.RecordAccepted(body.UserID)
		writeJSON(w, http.StatusOK, map[string]string{"status": "accepted"})
	}
}

// Stats handles GET /stats returning per-user request statistics.
func Stats(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.GetAll())
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
