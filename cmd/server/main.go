package main

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/theRohan2001/source-asia_backend_assessment/internal/handlers"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/limiter"
)

func main() {

	router := gin.Default()

	rateLimiter := limiter.NewRateLimiter(
		5,
		time.Minute,
	)

	router.POST(
		"/request",
		rateLimiter.Middleware(),
		handlers.RequestHandler,
	)

	router.GET(
		"/stats",
		handlers.StatsHandler(rateLimiter),
	)

	router.Run(":8000")
}