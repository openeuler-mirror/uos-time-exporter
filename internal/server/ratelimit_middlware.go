// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package server

import (
	"time"
	"time_exporter/pkg/ratelimit"

	"github.com/alecthomas/kingpin"
	"github.com/sirupsen/logrus"
)

var (
	rateLimitInterval *time.Duration
	rateLimitSize     *int
	UseRatelimit      *bool
)

func init() {
	rateLimitInterval = kingpin.Flag("rate_limit_interval",
		"rate limit interval").Default("1s").Duration()
	rateLimitSize = kingpin.Flag("rate_limit_size",
		"rate limit size").Default("100").Int()
	UseRatelimit = kingpin.Flag("use_ratelimit",
		"use rate limit").Bool()
}

func Ratelimit(ratelimiter *ratelimit.RateLimiter) HandlerFunc {
	logrus.Info("ratelimit middleware init")
	logrus.Debugf("ratelimit middleware init rateLimitInterval: %v, rateLimitSize: %v\n", *rateLimitInterval, *rateLimitSize)
	return func(req *Request) {
		// 使用客户端IP作为clientID
		clientID := req.Request.RemoteAddr
		if !ratelimiter.Allow(clientID) {
			logrus.Warnf("Rate limit exceeded for client: %s", clientID)
			req.Fail(429)
		}
	}
}
