package middlewares

import (
	"time"

	"MarketPlace/logging"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	RequestIDHeader  = "X-Request-ID"
	ContextRequestID = "request_id"
	ContextLogger    = "logger"
)

func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		start := time.Now()

		// Request ID
		requestID := c.GetHeader(RequestIDHeader)
		if requestID == "" {
			requestID = uuid.NewString()
		}

		c.Set(ContextRequestID, requestID)
		c.Header(RequestIDHeader, requestID)

		// Logger مخصوص همین Request
		requestLogger := logging.GetLogger().With(
			"request_id", requestID,
		)

		c.Set(ContextLogger, requestLogger)

		method := c.Request.Method
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		clientIP := c.ClientIP()

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		fields := []interface{}{
			"method", method,
			"path", path,
			"status", status,
			"latency_ms", latency.Milliseconds(),
			"client_ip", clientIP,
			"user_agent", c.Request.UserAgent(),
		}

		if len(c.Errors) > 0 {
			fields = append(fields,
				"errors", c.Errors.String(),
			)
		}

		requestLogger.Infow(
			"HTTP request completed",
			fields...,
		)
	}
}

// گرفتن Logger از Context
func GetLogger(c *gin.Context) *zap.SugaredLogger {
	if l, ok := c.Get(ContextLogger); ok {
		if logger, ok := l.(*zap.SugaredLogger); ok {
			return logger
		}
	}

	return logging.GetLogger()
}