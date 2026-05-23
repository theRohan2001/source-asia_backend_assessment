package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/theRohan2001/source-asia_backend_assessment/internal/product/models"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/product/store"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/product/urlvalidator"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/shared"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

// Handler holds the product store dependency.
type Handler struct {
	Store *store.Store
}

// New returns a Handler wired to the given store.
func New(s *store.Store) *Handler {
	return &Handler{Store: s}
}

// CreateProduct handles POST /products.
func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req models.CreateProductRequest
	if err := shared.DecodeJSON(r, &req); err != nil {
		shared.WriteError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		shared.WriteError(w, http.StatusBadRequest, "name is required and must not be empty")
		return
	}
	if strings.TrimSpace(req.SKU) == "" {
		shared.WriteError(w, http.StatusBadRequest, "sku is required and must not be empty")
		return
	}
	if err := urlvalidator.ValidateURLSlice(req.ImageURLs, "image_urls"); err != nil {
		shared.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := urlvalidator.ValidateURLSlice(req.VideoURLs, "video_urls"); err != nil {
		shared.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	detail, err := h.Store.CreateProduct(req.Name, req.SKU, req.ImageURLs, req.VideoURLs)
	if err != nil {
		if errors.Is(err, store.ErrDuplicateSKU) {
			shared.WriteError(w, http.StatusConflict,
				fmt.Sprintf("SKU %q already exists", req.SKU))
			return
		}
		shared.WriteError(w, http.StatusInternalServerError, "failed to create product")
		return
	}

	shared.WriteJSON(w, http.StatusCreated, detail)
}

// ListProducts handles GET /products.
func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit := defaultLimit
	if l := q.Get("limit"); l != "" {
		v, err := strconv.Atoi(l)
		if err != nil || v < 1 {
			shared.WriteError(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
		if v > maxLimit {
			v = maxLimit
		}
		limit = v
	}

	offset := 0
	if o := q.Get("offset"); o != "" {
		v, err := strconv.Atoi(o)
		if err != nil || v < 0 {
			shared.WriteError(w, http.StatusBadRequest, "offset must be a non-negative integer")
			return
		}
		offset = v
	}

	shared.WriteJSON(w, http.StatusOK, h.Store.ListProducts(limit, offset))
}

// GetProduct handles GET /products/{id}.
func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	detail, err := h.Store.GetProductByID(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			shared.WriteError(w, http.StatusNotFound, fmt.Sprintf("product %q not found", id))
			return
		}
		shared.WriteError(w, http.StatusInternalServerError, "failed to retrieve product")
		return
	}

	shared.WriteJSON(w, http.StatusOK, detail)
}

// AddMedia handles POST /products/{id}/media.
func (h *Handler) AddMedia(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req models.AddMediaRequest
	if err := shared.DecodeJSON(r, &req); err != nil {
		shared.WriteError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	if len(req.ImageURLs) == 0 && len(req.VideoURLs) == 0 {
		shared.WriteError(w, http.StatusBadRequest,
			"at least one of image_urls or video_urls must be provided and non-empty")
		return
	}
	if err := urlvalidator.ValidateURLSlice(req.ImageURLs, "image_urls"); err != nil {
		shared.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := urlvalidator.ValidateURLSlice(req.VideoURLs, "video_urls"); err != nil {
		shared.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	detail, err := h.Store.AppendMedia(id, req.ImageURLs, req.VideoURLs)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			shared.WriteError(w, http.StatusNotFound, fmt.Sprintf("product %q not found", id))
			return
		}
		shared.WriteError(w, http.StatusInternalServerError, "failed to add media")
		return
	}

	shared.WriteJSON(w, http.StatusOK, detail)
}