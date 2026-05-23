package product_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	phandlers "github.com/theRohan2001/source-asia_backend_assessment/internal/product/handlers"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/product/models"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/product/store"
)

// newServer wires up a fresh store + handler + mux for each test.
func newServer() *httptest.Server {
	s := store.New()
	h := phandlers.New(s)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /products", h.CreateProduct)
	mux.HandleFunc("GET /products", h.ListProducts)
	mux.HandleFunc("GET /products/{id}", h.GetProduct)
	mux.HandleFunc("POST /products/{id}/media", h.AddMedia)
	return httptest.NewServer(mux)
}

func postJSON(t *testing.T, srv *httptest.Server, path string, body any) *http.Response {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(srv.URL+path, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	return resp
}

func getJSON(t *testing.T, srv *httptest.Server, path string) *http.Response {
	t.Helper()
	resp, err := http.Get(srv.URL + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return resp
}

func decodeBody(t *testing.T, resp *http.Response, dst any) {
	t.Helper()
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}

// --- POST /products ---

func TestCreateProduct_Success(t *testing.T) {
	srv := newServer()
	defer srv.Close()

	resp := postJSON(t, srv, "/products", map[string]any{
		"name":       "Widget A",
		"sku":        "SKU-001",
		"image_urls": []string{"https://cdn.example.com/img-1.jpg"},
		"video_urls": []string{"https://cdn.example.com/demo.mp4"},
	})

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("want 201, got %d", resp.StatusCode)
	}

	var detail models.ProductDetail
	decodeBody(t, resp, &detail)
	if detail.ID == "" {
		t.Fatal("expected non-empty ID")
	}
	if detail.SKU != "SKU-001" {
		t.Fatalf("want SKU-001, got %s", detail.SKU)
	}
	if len(detail.ImageURLs) != 1 {
		t.Fatalf("want 1 image URL, got %d", len(detail.ImageURLs))
	}
}

func TestCreateProduct_DuplicateSKU(t *testing.T) {
	srv := newServer()
	defer srv.Close()

	body := map[string]any{"name": "Widget", "sku": "DUP-001"}
	postJSON(t, srv, "/products", body)
	resp := postJSON(t, srv, "/products", body)

	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("want 409, got %d", resp.StatusCode)
	}
}

func TestCreateProduct_EmptyName(t *testing.T) {
	srv := newServer()
	defer srv.Close()
	resp := postJSON(t, srv, "/products", map[string]any{"name": "", "sku": "SKU-X"})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", resp.StatusCode)
	}
}

func TestCreateProduct_EmptySKU(t *testing.T) {
	srv := newServer()
	defer srv.Close()
	resp := postJSON(t, srv, "/products", map[string]any{"name": "Widget", "sku": ""})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", resp.StatusCode)
	}
}

func TestCreateProduct_InvalidURL(t *testing.T) {
	srv := newServer()
	defer srv.Close()
	resp := postJSON(t, srv, "/products", map[string]any{
		"name":       "Widget",
		"sku":        "SKU-BAD",
		"image_urls": []string{"not-a-url"},
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", resp.StatusCode)
	}
}

func TestCreateProduct_TooManyURLs(t *testing.T) {
	srv := newServer()
	defer srv.Close()
	urls := make([]string, 21)
	for i := range urls {
		urls[i] = fmt.Sprintf("https://cdn.example.com/img-%d.jpg", i)
	}
	resp := postJSON(t, srv, "/products", map[string]any{
		"name": "Widget", "sku": "MANY", "image_urls": urls,
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("want 400 for >20 URLs, got %d", resp.StatusCode)
	}
}

// --- GET /products ---

func TestListProducts_DoesNotReturnURLArrays(t *testing.T) {
	srv := newServer()
	defer srv.Close()

	postJSON(t, srv, "/products", map[string]any{
		"name":       "Widget",
		"sku":        "LIST-001",
		"image_urls": []string{"https://cdn.example.com/img.jpg"},
	})

	resp := getJSON(t, srv, "/products")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", resp.StatusCode)
	}

	// Decode into raw map to verify image_urls is absent
	var raw struct {
		Data []map[string]any `json:"data"`
	}
	decodeBody(t, resp, &raw)
	if len(raw.Data) == 0 {
		t.Fatal("expected at least one product")
	}
	item := raw.Data[0]
	if _, hasImages := item["image_urls"]; hasImages {
		t.Fatal("list response must not include image_urls")
	}
	if _, hasVideos := item["video_urls"]; hasVideos {
		t.Fatal("list response must not include video_urls")
	}
	if _, hasCounts := item["image_count"]; !hasCounts {
		t.Fatal("list response must include image_count")
	}
}

func TestListProducts_Pagination(t *testing.T) {
	srv := newServer()
	defer srv.Close()

	for i := 0; i < 5; i++ {
		postJSON(t, srv, "/products", map[string]any{
			"name": fmt.Sprintf("P%d", i),
			"sku":  fmt.Sprintf("PAG-%d", i),
		})
	}

	resp := getJSON(t, srv, "/products?limit=2&offset=0")
	var lr models.ProductListResponse
	decodeBody(t, resp, &lr)
	if len(lr.Data) != 2 {
		t.Fatalf("want 2 items, got %d", len(lr.Data))
	}
	if lr.Total != 5 {
		t.Fatalf("want total=5, got %d", lr.Total)
	}
}

// --- GET /products/{id} ---

func TestGetProduct_FullDetail(t *testing.T) {
	srv := newServer()
	defer srv.Close()

	createResp := postJSON(t, srv, "/products", map[string]any{
		"name":       "Widget",
		"sku":        "DET-001",
		"image_urls": []string{"https://cdn.example.com/img.jpg"},
		"video_urls": []string{"https://cdn.example.com/vid.mp4"},
	})
	var created models.ProductDetail
	decodeBody(t, createResp, &created)

	resp := getJSON(t, srv, "/products/"+created.ID)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", resp.StatusCode)
	}

	var detail models.ProductDetail
	decodeBody(t, resp, &detail)
	if len(detail.ImageURLs) != 1 {
		t.Fatalf("want 1 image URL in detail, got %d", len(detail.ImageURLs))
	}
}

func TestGetProduct_NotFound(t *testing.T) {
	srv := newServer()
	defer srv.Close()
	resp := getJSON(t, srv, "/products/doesnotexist")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404, got %d", resp.StatusCode)
	}
}

// --- POST /products/{id}/media ---

func TestAddMedia_AppendsURLs(t *testing.T) {
	srv := newServer()
	defer srv.Close()

	createResp := postJSON(t, srv, "/products", map[string]any{
		"name": "Widget", "sku": "MED-001",
		"image_urls": []string{"https://cdn.example.com/img-1.jpg"},
	})
	var created models.ProductDetail
	decodeBody(t, createResp, &created)

	addResp := postJSON(t, srv, "/products/"+created.ID+"/media", map[string]any{
		"image_urls": []string{"https://cdn.example.com/img-2.jpg"},
	})
	if addResp.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", addResp.StatusCode)
	}

	var updated models.ProductDetail
	decodeBody(t, addResp, &updated)
	if len(updated.ImageURLs) != 2 {
		t.Fatalf("want 2 image URLs after append, got %d", len(updated.ImageURLs))
	}
}

func TestAddMedia_EmptyBody(t *testing.T) {
	srv := newServer()
	defer srv.Close()

	createResp := postJSON(t, srv, "/products", map[string]any{"name": "W", "sku": "MED-002"})
	var created models.ProductDetail
	decodeBody(t, createResp, &created)

	resp := postJSON(t, srv, "/products/"+created.ID+"/media",
		map[string]any{"image_urls": []string{}, "video_urls": []string{}})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", resp.StatusCode)
	}
}

func TestAddMedia_NotFound(t *testing.T) {
	srv := newServer()
	defer srv.Close()
	resp := postJSON(t, srv, "/products/ghost/media", map[string]any{
		"image_urls": []string{"https://cdn.example.com/img.jpg"},
	})
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404, got %d", resp.StatusCode)
	}
}