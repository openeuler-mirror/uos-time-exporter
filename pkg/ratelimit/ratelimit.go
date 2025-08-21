// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package ratelimit

import (
	"net/http"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// RateLimiter 限流器结构
type RateLimiter struct {
	requests map[string]*clientInfo
	mutex    sync.RWMutex
	limit    int
	window   time.Duration
}

type clientInfo struct {
	requests  []time.Time
	lastClean time.Time
}

// NewRateLimiter 创建新的限流器
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		requests: make(map[string]*clientInfo),
		limit:    limit,
		window:   window,
	}
}

// Allow 检查是否允许请求
func (rl *RateLimiter) Allow(clientID string) bool {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	now := time.Now()
	client, exists := rl.requests[clientID]
	if !exists {
		client = &clientInfo{
			requests:  make([]time.Time, 0),
			lastClean: now,
		}
		rl.requests[clientID] = client
	}

	// 清理过期请求
	rl.cleanExpiredRequests(client, now)

	// 检查是否超过限制
	if len(client.requests) >= rl.limit {
		return false
	}

	// 记录新请求
	client.requests = append(client.requests, now)
	return true
}

// cleanExpiredRequests 清理过期请求
func (rl *RateLimiter) cleanExpiredRequests(client *clientInfo, now time.Time) {
	cutoff := now.Add(-rl.window)
	validRequests := make([]time.Time, 0)

	for _, reqTime := range client.requests {
		if reqTime.After(cutoff) {
			validRequests = append(validRequests, reqTime)
		}
	}

	client.requests = validRequests
	client.lastClean = now
}

// Middleware HTTP中间件
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientID := r.RemoteAddr

		if !rl.Allow(clientID) {
			logrus.Warnf("Rate limit exceeded for client: %s", clientID)
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}
