// Package limiter implements a per-user, in-memory, rolling-window rate limiter.
//
// Window type: ROLLING.
// A request is accepted if the number of accepted timestamps in
// [now-window, now) is strictly less than maxRequests.
//
// Concurrency: a single sync.Mutex guards all shared state.
// The check-then-append is atomic within a single lock acquisition,
// so there is no TOCTOU window even under parallel requests for the same user.
package limiter

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/theRohan2001/source-asia_backend_assessment/internal/ratelimit/models"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/shared"
)

// contextKey is an unexported type to prevent context-key collisions with
// other packages.
type contextKey string

const requestBodyKey contextKey = "requestBody"

// RateLimiter tracks per-user request timestamps and enforces a rolling
// window limit.
type RateLimiter struct {
	maxRequests int
	window      time.Duration

	mu               sync.Mutex
	userRequests     map[string][]time.Time // user_id → accepted timestamps
	rejectedRequests map[string]int         // user_id → cumulative rejected count
}

// New returns an initialised RateLimiter.
func New(maxRequests int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		maxRequests:      maxRequests,
		window:           window,
		userRequests:     make(map[string][]time.Time),
		rejectedRequests: make(map[string]int),
	}
}

// Middleware returns an http.Handler middleware that:
//  1. Decodes and validates the JSON body.
//  2. Enforces the rolling-window rate limit for the request's user_id.
//  3. Stores the decoded RequestBody in the request context so downstream
//     handlers do not need to re-read the body.
func (r *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var body models.RequestBody
		if err := shared.DecodeJSON(req, &body); err != nil {
			shared.WriteError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
			return
		}

		userID := strings.TrimSpace(body.UserID)
		if userID == "" {
			shared.WriteError(w, http.StatusBadRequest, "user_id is required and must not be empty")
			return
		}
		if len(body.Payload) == 0 || string(body.Payload) == "null" {
			shared.WriteError(w, http.StatusBadRequest, "payload is required and must not be null")
			return
		}

		now := time.Now()
		r.mu.Lock()

		// Fresh slice — avoids shared-backing-array corruption from requests[:0].
		requests := r.userRequests[userID]
		valid := make([]time.Time, 0, len(requests))
		for _, ts := range requests {
			if now.Sub(ts) < r.window {
				valid = append(valid, ts)
			}
		}

		if len(valid) >= r.maxRequests {
			r.rejectedRequests[userID]++
			r.userRequests[userID] = valid
			r.mu.Unlock()

			// Retry-After: time until the oldest in-window request expires.
			retryAfter := r.window - now.Sub(valid[0])
			w.Header().Set("Retry-After", fmt.Sprintf("%.0f", retryAfter.Seconds()))
			shared.WriteError(w, http.StatusTooManyRequests,
				fmt.Sprintf("rate limit exceeded: maximum %d requests per %.0f seconds",
					r.maxRequests, r.window.Seconds()))
			return
		}

		valid = append(valid, now)
		r.userRequests[userID] = valid
		r.mu.Unlock()

		ctx := context.WithValue(req.Context(), requestBodyKey, body)
		next.ServeHTTP(w, req.WithContext(ctx))
	})
}

// RequestBodyFromContext retrieves the RequestBody stored by Middleware.
func RequestBodyFromContext(ctx context.Context) (models.RequestBody, bool) {
	body, ok := ctx.Value(requestBodyKey).(models.RequestBody)
	return body, ok
}

// Stats returns a snapshot of per-user statistics, pruning stale timestamps
// and evicting idle users to prevent unbounded map growth.
func (r *RateLimiter) Stats() models.StatsResponse {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	resp := models.StatsResponse{Users: make(map[string]models.UserStats)}

	for userID, requests := range r.userRequests {
		valid := make([]time.Time, 0, len(requests))
		for _, ts := range requests {
			if now.Sub(ts) < r.window {
				valid = append(valid, ts)
			}
		}

		rejected := r.rejectedRequests[userID]
		if len(valid) == 0 && rejected == 0 {
			delete(r.userRequests, userID)
			continue
		}

		r.userRequests[userID] = valid
		resp.Users[userID] = models.UserStats{
			AcceptedCurrentWindow: len(valid),
			RejectedTotal:         rejected,
		}
	}

	return resp
}