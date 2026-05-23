package router

import (
	"net/http"

	"github.com/theRohan2001/source-asia_backend_assessment/internal/limiter"
	rlhandlers "github.com/theRohan2001/source-asia_backend_assessment/internal/ratelimit/handlers"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/shared"
)

// New builds and returns the HTTP mux for the rate-limit API.
func New(rl *limiter.RateLimiter) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("POST /request",
		rl.Middleware(http.HandlerFunc(rlhandlers.RequestHandler)),
	)
	mux.HandleFunc("GET /stats", rlhandlers.StatsHandler(rl))

	return shared.Logger(mux)
}