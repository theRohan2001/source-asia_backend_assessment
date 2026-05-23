package ratelimit_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/theRohan2001/source-asia_backend_assessment/internal/limiter"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/ratelimit/models"
)

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
})

func makeRequest(t *testing.T, userID string, payload any) *http.Request {
	t.Helper()
	b, err := json.Marshal(map[string]any{"user_id": userID, "payload": payload})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/request", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func doRequest(rl *limiter.RateLimiter, req *http.Request) int {
	rr := httptest.NewRecorder()
	rl.Middleware(okHandler).ServeHTTP(rr, req)
	return rr.Code
}

func TestAcceptsUpToLimit(t *testing.T) {
	rl := limiter.New(5, time.Minute)
	for i := 0; i < 5; i++ {
		if code := doRequest(rl, makeRequest(t, "u1", "ping")); code != http.StatusOK {
			t.Fatalf("request %d: want 200, got %d", i+1, code)
		}
	}
}

func TestRejectsOverLimit(t *testing.T) {
	rl := limiter.New(5, time.Minute)
	for i := 0; i < 5; i++ {
		doRequest(rl, makeRequest(t, "u1", "ping"))
	}
	if code := doRequest(rl, makeRequest(t, "u1", "ping")); code != http.StatusTooManyRequests {
		t.Fatalf("6th request: want 429, got %d", code)
	}
}

func TestLimitsArePerUser(t *testing.T) {
	rl := limiter.New(5, time.Minute)
	for i := 0; i < 5; i++ {
		doRequest(rl, makeRequest(t, "u1", "ping"))
	}
	if code := doRequest(rl, makeRequest(t, "u2", "ping")); code != http.StatusOK {
		t.Fatalf("u2 first request: want 200, got %d", code)
	}
}

func TestWindowExpiry(t *testing.T) {
	rl := limiter.New(2, 100*time.Millisecond)
	doRequest(rl, makeRequest(t, "u1", "ping"))
	doRequest(rl, makeRequest(t, "u1", "ping"))

	if code := doRequest(rl, makeRequest(t, "u1", "ping")); code != http.StatusTooManyRequests {
		t.Fatalf("want 429 before expiry, got %d", code)
	}
	time.Sleep(120 * time.Millisecond)
	if code := doRequest(rl, makeRequest(t, "u1", "ping")); code != http.StatusOK {
		t.Fatalf("want 200 after expiry, got %d", code)
	}
}

func TestConcurrentNeverExceedsLimit(t *testing.T) {
	const limit, goroutines = 5, 50
	rl := limiter.New(limit, time.Minute)

	var wg sync.WaitGroup
	var mu sync.Mutex
	accepted := 0

	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			if doRequest(rl, makeRequest(t, "concurrent-user", "ping")) == http.StatusOK {
				mu.Lock()
				accepted++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if accepted > limit {
		t.Fatalf("accepted %d, limit is %d", accepted, limit)
	}
	if accepted != limit {
		t.Fatalf("want exactly %d accepted, got %d", limit, accepted)
	}
}

func TestInvalidJSON(t *testing.T) {
	rl := limiter.New(5, time.Minute)
	req := httptest.NewRequest(http.MethodPost, "/request", bytes.NewBufferString(`{bad`))
	req.Header.Set("Content-Type", "application/json")
	if code := doRequest(rl, req); code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", code)
	}
}

func TestEmptyUserID(t *testing.T) {
	rl := limiter.New(5, time.Minute)
	req := httptest.NewRequest(http.MethodPost, "/request",
		bytes.NewBufferString(`{"user_id":"","payload":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	if code := doRequest(rl, req); code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", code)
	}
}

func TestNullPayload(t *testing.T) {
	rl := limiter.New(5, time.Minute)
	req := httptest.NewRequest(http.MethodPost, "/request",
		bytes.NewBufferString(`{"user_id":"u1","payload":null}`))
	req.Header.Set("Content-Type", "application/json")
	if code := doRequest(rl, req); code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", code)
	}
}

func TestStatsAcceptedCount(t *testing.T) {
	rl := limiter.New(5, time.Minute)
	for i := 0; i < 3; i++ {
		doRequest(rl, makeRequest(t, "stats-user", "ping"))
	}
	u, ok := rl.Stats().Users["stats-user"]
	if !ok {
		t.Fatal("stats-user missing")
	}
	if u.AcceptedCurrentWindow != 3 {
		t.Fatalf("want 3, got %d", u.AcceptedCurrentWindow)
	}
}

func TestStatsRejectedCount(t *testing.T) {
	rl := limiter.New(2, time.Minute)
	for i := 0; i < 4; i++ {
		doRequest(rl, makeRequest(t, "rej-user", "ping"))
	}
	if u := rl.Stats().Users["rej-user"]; u.RejectedTotal != 2 {
		t.Fatalf("want RejectedTotal=2, got %d", u.RejectedTotal)
	}
}

func TestRetryAfterHeader(t *testing.T) {
	rl := limiter.New(1, time.Minute)
	doRequest(rl, makeRequest(t, "ra-user", "ping"))

	rr := httptest.NewRecorder()
	rl.Middleware(okHandler).ServeHTTP(rr, makeRequest(t, "ra-user", "ping"))
	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("want 429, got %d", rr.Code)
	}
	if rr.Header().Get("Retry-After") == "" {
		t.Fatal("Retry-After header missing")
	}
}

func TestRequestBodyInContext(t *testing.T) {
	rl := limiter.New(5, time.Minute)
	var got models.RequestBody

	capture := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := limiter.RequestBodyFromContext(r.Context())
		if !ok {
			t.Error("body not in context")
		}
		got = body
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	rl.Middleware(capture).ServeHTTP(rr, makeRequest(t, "ctx-user", "hello"))
	if got.UserID != "ctx-user" {
		t.Fatalf("want ctx-user, got %q", got.UserID)
	}
}