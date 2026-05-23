package handlers

import (
	"net/http"

	"github.com/theRohan2001/source-asia_backend_assessment/internal/limiter"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/shared"
)

// StatsHandler handles GET /stats.
// Returns per-user rate-limit statistics as JSON.
func StatsHandler(rl *limiter.RateLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		shared.WriteJSON(w, http.StatusOK, rl.Stats())
	}
}