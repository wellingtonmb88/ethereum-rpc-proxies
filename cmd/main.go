package main

import (
	"context"
	"ethereum-proxy/app/cache"
	"ethereum-proxy/app/eth"
	"net/http"
	"sync"

	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/healthcheck"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	CacheTTLSeconds = 30
	APIVersion      = "v1"
)

var (
	appLogger *slog.Logger

	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ethereum-proxy_http_requests_total",
			Help: "Total number of HTTP requests processed.",
		},
		[]string{"path", "method", "status"},
	)

	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "ethereum-proxy_http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"path", "method", "status"},
	)

	cacheHits = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "ethereum-proxy_cache_hits_total",
			Help: "Total number of cache hits.",
		},
	)
	cacheMisses = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "ethereum-proxy_cache_misses_total",
			Help: "Total number of cache misses.",
		},
	)
)

type AppHandlers struct {
	cacheRepo  cache.CacheRepository
	ethService eth.EthereumClient
}

func init() {
	appLogger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,
	}))
	slog.SetDefault(appLogger)
	appLogger.Info("Application initializing...")

	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(httpRequestDuration)
	prometheus.MustRegister(cacheHits)
	prometheus.MustRegister(cacheMisses)
}

func newAppHandlers(cacheRepo cache.CacheRepository, ethService eth.EthereumClient) *AppHandlers {
	return &AppHandlers{
		cacheRepo:  cacheRepo,
		ethService: ethService,
	}
}

func main() {
	app := fiber.New()

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		appLogger.Error("Environment variable REDIS_ADDR not set. Please define it in your .env file or as an environment variable.")
		os.Exit(1)
	}
	realCacheRepo, err := cache.NewRedisCache(redisAddr)
	if err != nil {
		appLogger.Error("Failed to initialize CacheRepository", slog.Any("error", err))
		os.Exit(1)
	}
	appLogger.Info("CacheRepository successfully initialized!", slog.String("redis_addr", redisAddr))

	providers := configNodeProviders()
	if len(providers) == 0 {
		appLogger.Warn("No valid Ethereum provider configured. Ethereum calls will fail.")
	}

	ethService := eth.NewEthService(providers, 10*time.Second)
	appLogger.Info("Ethereum service successfully initialized!", slog.Int("num_providers", len(providers)))

	handlers := newAppHandlers(realCacheRepo, ethService)

	app.Use(loggerMiddleware)

	/*
		LivenessEndpoint:  "/livez",
		ReadinessEndpoint: "/readyz",
	*/
	app.Use(healthcheck.New())

	app.Use(recover.New())

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*", // Allow all origins for development; restrict in production
		AllowMethods: "GET,HEAD",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	app.Use(helmet.New())

	app.Use(limiter.New(limiter.Config{
		Max:        50,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			appLogger.Warn("Request limit reached", slog.String("ip", c.IP()), slog.String("path", c.Path()))
			return c.Status(fiber.StatusTooManyRequests).SendString("You have reached the request limit. Please try again later.")
		},
	}))

	api := app.Group("/api/" + APIVersion)

	api.Get("/eth/balance/:address", handlers.getEthBalanceHandler)

	metricsPort := os.Getenv("METRICS_PORT")
	if metricsPort == "" {
		metricsPort = "9000"
	}
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	metricsServer := &http.Server{
		Addr:    ":" + metricsPort,
		Handler: mux,
	}

	gracefulShutdown(app, metricsServer)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		appLogger.Info("Server Fiber listening", slog.String("port", port))
		if err := app.Listen(":" + port); err != nil {
			appLogger.Error("Erro starting Server Fiber", slog.Any("error", err))
		}
	}()

	go func() {
		defer wg.Done()
		appLogger.Info("Server Metrics Prometheus listening", slog.String("port", metricsPort))
		if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Error("Error starting Server Metrics Prometheus", slog.Any("error", err))
		}
	}()

	wg.Wait()
	appLogger.Info("All servers have shut down gracefully.")
	os.Exit(0)
}

func configNodeProviders() []eth.EthNodeProvider {
	var providers []eth.EthNodeProvider

	alchemyURL := os.Getenv("ALCHEMY_URL")
	if alchemyURL != "" {
		if p, err := eth.NewAlchemyProvider(alchemyURL); err == nil {
			providers = append(providers, p)
		} else {
			appLogger.Error("Error initializing AlchemyProvider", slog.Any("error", err))
		}
	}

	infuraURL := os.Getenv("INFURA_URL")
	if infuraURL != "" {
		if p, err := eth.NewInfuraProvider(infuraURL); err == nil {
			providers = append(providers, p)
		} else {
			appLogger.Error("Error initializing InfuraProvider", slog.Any("error", err))
		}
	}

	quicknodeURL := os.Getenv("QUICKNODE_URL")
	if quicknodeURL != "" {
		if p, err := eth.NewQuickNodeProvider(quicknodeURL); err == nil {
			providers = append(providers, p)
		} else {
			appLogger.Error("Error initializing QuickNodeProvider", slog.Any("error", err))
		}
	}

	return providers
}

func gracefulShutdown(app *fiber.App, metricsServer *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		appLogger.Info("Shutdown signal received for metrics server. Starting graceful shutdown...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			appLogger.Error("Erro shutting down Server Fiber", slog.Any("error", err))
		} else {
			appLogger.Info("Server Fiber shutdown successfully.")
		}

		if err := metricsServer.Shutdown(shutdownCtx); err != nil {
			appLogger.Error("Erro shutting down Server Metrics", slog.Any("error", err))
		} else {
			appLogger.Info("Server Metrics shutdown successfully.")
		}
	}()
}
