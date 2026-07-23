package middlewares

import (
	"strconv"
	"time"

	"MarketPlace/logging"
	"MarketPlace/pkg/metrics"

	"github.com/gin-gonic/gin"
)

func PrometheusMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {

		// Request وارد سیستم شد
		metrics.HttpRequestsInProgress.Inc()
		defer metrics.HttpRequestsInProgress.Dec()

		start := time.Now()

		// اجرای Handler
		c.Next()

		duration := time.Since(start).Seconds()

		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		method := c.Request.Method
		status := strconv.Itoa(c.Writer.Status())

		// Counter
		metrics.HttpRequestsTotal.
			WithLabelValues(path, method, status).
			Inc()

		// Histogram
		metrics.HttpDuration.
			WithLabelValues(path, method, status).
			Observe(duration)

		// Debug Log
		logging.GetLogger().Debugw(
			"http metric recorded",
			"path", path,
			"method", method,
			"status", status,
			"duration_ms", duration*1000,
		)
	}
}