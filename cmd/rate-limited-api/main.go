package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/theRohan2001/source-asia_backend_assessment/internal/config"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/limiter"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/ratelimit/router"
)

func main() {
	cfg := config.LoadRateLimit()
	rl := limiter.New(cfg.RateLimitRequests, cfg.RateLimitWindow)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router.New(rl),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("[ratelimit-api] listening on :%s  (limit: %d req / %.0fs)",
			cfg.Port, cfg.RateLimitRequests, cfg.RateLimitWindow.Seconds())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[ratelimit-api] server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[ratelimit-api] shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[ratelimit-api] forced shutdown: %v", err)
	}
	log.Println("[ratelimit-api] exited cleanly")
}