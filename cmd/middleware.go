package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
)

func loggerMiddleware(c *fiber.Ctx) error {
	start := time.Now()

	err := c.Next()

	latency := time.Since(start)
	status := c.Response().StatusCode()
	method := c.Method()
	path := c.Path()
	ip := c.IP()
	userAgent := c.Get(fiber.HeaderUserAgent)

	logLevel := slog.LevelInfo
	if status >= http.StatusBadRequest && status < http.StatusInternalServerError {
		logLevel = slog.LevelWarn
	} else if status >= http.StatusInternalServerError {
		logLevel = slog.LevelError
	}

	appLogger.Log(c.Context(), logLevel, "HTTP Request",
		slog.String("method", method),
		slog.String("path", path),
		slog.Int("status", status),
		slog.String("ip", ip),
		slog.String("latency", latency.String()),
		slog.String("user_agent", userAgent),
		slog.String("request_id", c.Get(fiber.HeaderXRequestID)),
		slog.Any("error", err),
	)

	statusCode := fmt.Sprintf("%d", status)
	httpRequestsTotal.WithLabelValues(path, method, statusCode).Inc()
	httpRequestDuration.WithLabelValues(path, method, statusCode).Observe(latency.Seconds())
	return err
}
