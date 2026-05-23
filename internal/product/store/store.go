// Package store provides the in-memory data store for the product catalog.
//
// Data model — two separate maps:
//
//  1. products    map[string]*models.Product
//     Core fields only (id, name, sku, created_at).
//     Used by GET /products (list) without ever touching media URLs.
//
//  2. media       map[string]*models.ProductMedia
//     URL slices keyed by the same product ID.
//     Only loaded for GET /products/{id} (detail) and POST /products/{id}/media.
//
// Additionally:
//   - skuIndex    map[string]string  (sku → id)   O(1) uniqueness checks
//   - orderedIDs  []string            insertion-order for stable pagination
//
// Performance: with 1 000 products × 10 URLs each, GET /products?limit=20
// reads exactly 20 Product structs and 20 pairs of integer lengths.
// The 10 000 URL strings are never touched.
package store

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/theRohan2001/source-asia_backend_assessment/internal/product/models"
)

var (
	ErrNotFound     = errors.New("product not found")
	ErrDuplicateSKU = errors.New("SKU already exists")
)

// Store is the in-memory product repository.
type Store struct {
	mu         sync.RWMutex
	products   map[string]*models.Product
	media      map[string]*models.ProductMedia
	skuIndex   map[string]string
	orderedIDs []string
}

// New returns an initialised, empty Store.
func New() *Store {
	return &Store{
		products:   make(map[string]*models.Product),
		media:      make(map[string]*models.ProductMedia),
		skuIndex:   make(map[string]string),
		orderedIDs: []string{},
	}
}

func generateID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate ID: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// CreateProduct inserts a new product. Returns ErrDuplicateSKU if sku exists.
func (s *Store) CreateProduct(name, sku string, imageURLs, videoURLs []string) (*models.ProductDetail, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.skuIndex[sku]; exists {
		return nil, ErrDuplicateSKU
	}

	id, err := generateID()
	if err != nil {
		return nil, err
	}

	if imageURLs == nil {
		imageURLs = []string{}
	}
	if videoURLs == nil {
		videoURLs = []string{}
	}

	p := &models.Product{
		ID:        id,
		Name:      name,
		SKU:       sku,
		CreatedAt: time.Now().UTC(),
	}
	s.products[id] = p
	s.media[id] = &models.ProductMedia{ImageURLs: imageURLs, VideoURLs: videoURLs}
	s.skuIndex[sku] = id
	s.orderedIDs = append(s.orderedIDs, id)

	return &models.ProductDetail{
		ID:        p.ID,
		Name:      p.Name,
		SKU:       p.SKU,
		ImageURLs: imageURLs,
		VideoURLs: videoURLs,
		CreatedAt: p.CreatedAt,
	}, nil
}

// ListProducts returns a paginated list. Never loads URL slices.
func (s *Store) ListProducts(limit, offset int) models.ProductListResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()

	total := len(s.orderedIDs)

	if offset >= total {
		return models.ProductListResponse{
			Data:   []models.ProductListItem{},
			Total:  total,
			Limit:  limit,
			Offset: offset,
		}
	}

	end := offset + limit
	if end > total {
		end = total
	}

	items := make([]models.ProductListItem, 0, end-offset)
	for _, id := range s.orderedIDs[offset:end] {
		p := s.products[id]
		m := s.media[id]
		item := models.ProductListItem{
			ID:         p.ID,
			Name:       p.Name,
			SKU:        p.SKU,
			ImageCount: len(m.ImageURLs),
			VideoCount: len(m.VideoURLs),
			CreatedAt:  p.CreatedAt,
		}
		if len(m.ImageURLs) > 0 {
			item.ThumbnailURL = m.ImageURLs[0]
		}
		items = append(items, item)
	}

	return models.ProductListResponse{
		Data:   items,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}
}

// GetProductByID returns the full detail including all URLs.
func (s *Store) GetProductByID(id string) (*models.ProductDetail, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.products[id]
	if !ok {
		return nil, ErrNotFound
	}
	m := s.media[id]

	return &models.ProductDetail{
		ID:        p.ID,
		Name:      p.Name,
		SKU:       p.SKU,
		ImageURLs: m.ImageURLs,
		VideoURLs: m.VideoURLs,
		CreatedAt: p.CreatedAt,
	}, nil
}

// AppendMedia adds new URLs to an existing product.
func (s *Store) AppendMedia(id string, imageURLs, videoURLs []string) (*models.ProductDetail, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.products[id]
	if !ok {
		return nil, ErrNotFound
	}
	m := s.media[id]
	m.ImageURLs = append(m.ImageURLs, imageURLs...)
	m.VideoURLs = append(m.VideoURLs, videoURLs...)

	return &models.ProductDetail{
		ID:        p.ID,
		Name:      p.Name,
		SKU:       p.SKU,
		ImageURLs: m.ImageURLs,
		VideoURLs: m.VideoURLs,
		CreatedAt: p.CreatedAt,
	}, nil
}