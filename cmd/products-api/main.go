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
	phandlers "github.com/theRohan2001/source-asia_backend_assessment/internal/product/handlers"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/product/store"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/shared"
)

func main() {
	cfg := config.LoadProduct()

	s := store.New()
	h := phandlers.New(s)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /products", h.CreateProduct)
	mux.HandleFunc("GET /products", h.ListProducts)
	mux.HandleFunc("GET /products/{id}", h.GetProduct)
	mux.HandleFunc("POST /products/{id}/media", h.AddMedia)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      shared.Logger(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("[product-api] listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[product-api] server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[product-api] shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[product-api] forced shutdown: %v", err)
	}
	log.Println("[product-api] exited cleanly")
}