package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/theRohan2001/source-asia_backend_assessment/internal/limiter"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/models"
)

func RequestHandler(ctx *gin.Context) {

	value, exists := ctx.Get("requestBody")

	if !exists {
		ctx.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": "request body missing",
			},
		)
		return
	}

	body := value.(models.RequestBody)

	ctx.JSON(
		http.StatusCreated,
		gin.H{
			"status":  "accepted",
			"user_id": body.UserID,
			"payload": body.Payload,
		},
	)
}

func StatsHandler(
	rateLimiter *limiter.RateLimiter,
) gin.HandlerFunc {

	return func(ctx *gin.Context) {

		stats := rateLimiter.Stats()

		ctx.JSON(
			http.StatusOK,
			stats,
		)
	}
}