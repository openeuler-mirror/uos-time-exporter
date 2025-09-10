// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewRateLimiter(t *testing.T) {
	tests := []struct {
		name   string
		limit  int
		window time.Duration
	}{
		{"Normal", 10, time.Second},
		{"SmallLimit", 1, time.Minute},
		{"LargeLimit", 1000, time.Millisecond * 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rl := NewRateLimiter(tt.limit, tt.window)
			if rl == nil {
				t.Fatal("expected non-nil rate limiter")
			}
			if rl.limit != tt.limit {
				t.Errorf("expected limit %d, got %d", tt.limit, rl.limit)
			}
			if rl.window != tt.window {
				t.Errorf("expected window %v, got %v", tt.window, rl.window)
			}
		})
	}
}

func TestRateLimiter_Allow(t *testing.T) {
	rl := NewRateLimiter(2, time.Second)
	clientID := "test-client"

	// First request should be allowed
	if !rl.Allow(clientID) {
		t.Error("first request should be allowed")
	}

	// Second request should be allowed
	if !rl.Allow(clientID) {
		t.Error("second request should be allowed")
	}

	// Third request should be denied (exceeds limit)
	if rl.Allow(clientID) {
		t.Error("third request should be denied")
	}
}

func TestRateLimiter_AllowAfterWindow(t *testing.T) {
	rl := NewRateLimiter(1, time.Millisecond*100)
	clientID := "test-client"

	// First request should be allowed
	if !rl.Allow(clientID) {
		t.Error("first request should be allowed")
	}

	// Second request should be denied
	if rl.Allow(clientID) {
		t.Error("second request should be denied")
	}

	// Wait for window to pass
	time.Sleep(time.Millisecond * 150)

	// Third request should be allowed after window
	if !rl.Allow(clientID) {
		t.Error("request after window should be allowed")
	}
}

func TestRateLimiter_Middleware(t *testing.T) {
	rl := NewRateLimiter(1, time.Second)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	middleware := rl.Middleware(handler)

	// First request should succeed
	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.RemoteAddr = "127.0.0.1:12345"
	w1 := httptest.NewRecorder()
	middleware.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w1.Code)
	}

	// Second request should be rate limited
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.RemoteAddr = "127.0.0.1:12345"
	w2 := httptest.NewRecorder()
	middleware.ServeHTTP(w2, req2)

	if w2.Code != http.StatusTooManyRequests {
		t.Errorf("expected status 429, got %d", w2.Code)
	}
}

func TestRateLimiter_DifferentClients(t *testing.T) {
	rl := NewRateLimiter(1, time.Second)

	client1 := "client1"
	client2 := "client2"

	// Both clients should be allowed their first request
	if !rl.Allow(client1) {
		t.Error("client1 first request should be allowed")
	}

	if !rl.Allow(client2) {
		t.Error("client2 first request should be allowed")
	}

	// Both clients should be denied their second request
	if rl.Allow(client1) {
		t.Error("client1 second request should be denied")
	}

	if rl.Allow(client2) {
		t.Error("client2 second request should be denied")
	}
}

