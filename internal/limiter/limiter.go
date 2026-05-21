package limiter

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/theRohan2001/source-asia_backend_assessment/internal/models"
)

type RateLimiter struct {
	MaxRequestPerWindow int
	RateLimitWindow     time.Duration

	mu sync.Mutex

	userRequests     map[string][]time.Time
	rejectedRequests map[string]int
}

func NewRateLimiter(
	request int,
	window time.Duration,
) *RateLimiter {

	return &RateLimiter{
		MaxRequestPerWindow: request,
		RateLimitWindow:     window,
		userRequests:        make(map[string][]time.Time),
		rejectedRequests:    make(map[string]int),
	}
}

func (r *RateLimiter) Middleware() gin.HandlerFunc {

	return func(ctx *gin.Context) {

		var body models.RequestBody

		err := ctx.ShouldBindJSON(&body)

		if err != nil {
			ctx.AbortWithStatusJSON(
				http.StatusBadRequest,
				gin.H{
					"error": "invalid JSON",
				},
			)
			return
		}

		userID := strings.TrimSpace(body.UserID)

		if userID == "" {
			ctx.AbortWithStatusJSON(
				http.StatusBadRequest,
				gin.H{
					"error": "user_id is required",
				},
			)
			return
		}

		now := time.Now()

		r.mu.Lock()

		requests := r.userRequests[userID]

		valid := requests[:0]

		for _, ts := range requests {
			if now.Sub(ts) < r.RateLimitWindow {
				valid = append(valid, ts)
			}
		}

		if len(valid) >= r.MaxRequestPerWindow {

			r.rejectedRequests[userID]++

			r.userRequests[userID] = valid

			r.mu.Unlock()

			ctx.Header("Retry-After", "60")

			ctx.AbortWithStatusJSON(
				http.StatusTooManyRequests,
				gin.H{
					"error": "rate limit exceeded",
				},
			)

			return
		}

		valid = append(valid, now)

		r.userRequests[userID] = valid

		r.mu.Unlock()

		ctx.Set("requestBody", body)

		ctx.Next()
	}
}

func (r *RateLimiter) Stats() models.StatsResponse {

	response := models.StatsResponse{
		Users: make(map[string]models.UserStats),
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()

	for userID, requests := range r.userRequests {

		valid := requests[:0]

		for _, ts := range requests {
			if now.Sub(ts) < r.RateLimitWindow {
				valid = append(valid, ts)
			}
		}

		r.userRequests[userID] = valid

		response.Users[userID] = models.UserStats{
			AcceptedCurrentWindow: len(valid),
			RejectedTotal:         r.rejectedRequests[userID],
		}
	}

	return response
}