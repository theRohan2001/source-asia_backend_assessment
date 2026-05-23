package models

import (
	"encoding/json"
	"time"
)

// =============================================================================
// Part 1 — Rate Limiter
// =============================================================================

// RequestBody is the expected JSON body for POST /request.
// Payload is json.RawMessage so handlers can decode it into a concrete type
// without re-reading the HTTP body, and so arbitrary valid JSON is accepted.
type RequestBody struct {
	UserID  string          `json:"user_id"`
	Payload json.RawMessage `json:"payload"`
}

// AcceptedResponse is the success body for POST /request (200 OK).
type AcceptedResponse struct {
	Status  string          `json:"status"`  // always "accepted"
	UserID  string          `json:"user_id"`
	Payload json.RawMessage `json:"payload"`
}

// UserStats holds per-user rate-limit statistics.
type UserStats struct {
	// AcceptedCurrentWindow is accepted requests within the current rolling window.
	AcceptedCurrentWindow int `json:"accepted_current_window"`

	// RejectedTotal is cumulative across the lifetime of the process.
	RejectedTotal int `json:"rejected_total"`
}

// StatsResponse is the body for GET /stats.
type StatsResponse struct {
	Users map[string]UserStats `json:"users"`
}

// =============================================================================
// Part 2 — Products
// =============================================================================

// Product is the core product record (no media — kept separate for list perf).
type Product struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	SKU       string    `json:"sku"`
	CreatedAt time.Time `json:"created_at"`
}

// ProductMedia holds URL slices for one product, stored separately so
// GET /products never loads them.
type ProductMedia struct {
	ImageURLs []string `json:"image_urls"`
	VideoURLs []string `json:"video_urls"`
}

// CreateProductRequest is the JSON body for POST /products.
type CreateProductRequest struct {
	Name      string   `json:"name"`
	SKU       string   `json:"sku"`
	ImageURLs []string `json:"image_urls"`
	VideoURLs []string `json:"video_urls"`
}

// AddMediaRequest is the JSON body for POST /products/{id}/media.
type AddMediaRequest struct {
	ImageURLs []string `json:"image_urls"`
	VideoURLs []string `json:"video_urls"`
}

// ProductListItem is returned by GET /products.
// Deliberately omits image_urls / video_urls arrays.
type ProductListItem struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	SKU          string    `json:"sku"`
	ImageCount   int       `json:"image_count"`
	VideoCount   int       `json:"video_count"`
	ThumbnailURL string    `json:"thumbnail_url,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// ProductListResponse wraps the paginated list response.
type ProductListResponse struct {
	Data   []ProductListItem `json:"data"`
	Total  int               `json:"total"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
}

// ProductDetail is returned by GET /products/{id} — full media included.
type ProductDetail struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	SKU       string    `json:"sku"`
	ImageURLs []string  `json:"image_urls"`
	VideoURLs []string  `json:"video_urls"`
	CreatedAt time.Time `json:"created_at"`
}

// =============================================================================
// Shared
// =============================================================================

// ErrorResponse is the standard error envelope for all 4xx/5xx responses.
type ErrorResponse struct {
	Error string `json:"error"`
}