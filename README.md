# 🚀 Golang service that proxies the eth_getBalance RPC endpoint from the Ethereum execution layer.

This project is a Go API built with the [Fiber](https://gofiber.io/) web framework, serving as a caching service using **Redis** and a proxy for the **Ethereum RPC** service. It's designed with a focus on resilience, security, and observability, incorporating essential middlewares and structured logging.

## ✨ Features

  * **Web API with Fiber**: Fast and efficient framework for HTTP requests.
  * **Data Caching with Redis**:
      * Ethereum balance caching (`/eth/balance/:address`) with TTL (Time-To-Live).
  * **Ethereum RPC Service**:
      * Abstraction for fetching Ethereum address balances.
      * Supports multiple providers (Alchemy, Infura, QuickNode) with failover and retry logic.
  * **Essential Fiber Middlewares**:
      * **Graceful Shutdown**: Elegant server shutdown to prevent request loss.
      * **Rate Limiting**: Limits the number of requests per IP to prevent abuse.
      * **CORS (Cross-Origin Resource Sharing)**: Allows/restricts requests from different origins.
      * **Helmet**: Adds HTTP security headers to mitigate common vulnerabilities.
      * **Recover**: Recovers from unexpected panics, preventing the server from crashing.
  * **Structured Logging with `log/slog`**:
      * Context-rich (JSON) logs for easy analysis and integration with observability tools.
      * Custom logging middleware for HTTP requests.
  * **API Versioning**: All routes are prefixed with `/api/v1/`.
  * **Robust Testing**:
      * Test suite using `testify`.
      * Integration tests for Redis using [Testcontainers](https://testcontainers.com/).
      * Mocks for the Ethereum service for isolated unit tests.
  * **Local Orchestration with Docker Compose**: Easy setup of a local Redis environment for development.

## 📦 Project Structure

```
exercise_1/
├── cmd/
│   └── main_test.go                  # Tests for the main application
│   └── main.go                       # Main Go application entry point (Fiber server)
│   └── handler.go                    # HTTP handlers for the API endpoints
│   └── middleware.go                 # Fiber middlewares (logging, CORS, rate limiting, etc.)
├── app/
│   └── cache/
│   │    └── redis_cache.go           # Redis Cache Repository implementation
│   │    └── redis_cache_test.go      # Tests for the Cache Repository
│   │    └── cache_repository.go      # Cache Repository interface
│   └──eth/
│       └── ethereum_client.go       # Ethereum RPC client implementation
│       └── ethereum_client_test.go  # Tests for the Ethereum client
│       └── provider_interfaces.go   # Interfaces for Ethereum providers
├── infra/k8s/
│          └── deployment.yaml               # Kubernetes deployment configuration of the application
│          └── hpa.yaml                      # Kubernetes horizontal pod autoscaler configuration
│          └── metrics-service.yaml          # Kubernetes metrics service configuration
│          └── redis-deployment.yaml         # Kubernetes redis deployment configuration
│          └── secret.yaml                   # Kubernetes  secret configuration for sensitive data
├── go.mod                       # Go modules and dependencies
├── go.sum                       # Dependency checksums
├── Dockerfile                    # Dockerfile for building the application image
├── docker-compose.yaml          # Docker Compose configuration for local Redis and application
└── README.md                    # This file
```

## ⚙️ Prerequisites

  * [Go (version 1.24 or higher)](https://golang.org/doc/install)
  * [Docker Desktop](https://www.docker.com/products/docker-desktop/) (for local Kubernetes, Redis and Testcontainers)
  * [Docker Compose](https://docs.docker.com/compose/install/) (for local development)
  * [Configure Kind Cluster for Docker Desktop](https://kind.sigs.k8s.io/docs/user/quick-start/#installation)

## 🚀 How to Run

### 1\. Configure

#### Option A: Running with Docker Compose (Development)

To run locally, use Docker Compose:

```bash
make docker-up
```
 
#### Option B: Running Kubernetes with Kind (Simulated Production/Real Environments)

To run in a Kubernetes environment, you can use **Kind** (Kubernetes in Docker):
```bash
make kind-create
make build
make kind-load-app-build
make k8s-deploy
make k8s-port-forward
```

The API will be available at `http://localhost:8080` (or your configured port).

The Prometheus metrics endpoint will be available at `http://localhost:9000/metrics`.

The Prometheus internal service will be available at `http://localhost:9090`.

### 2\. Configure Environment Variables

Create a `.env` file or export the following environment variables:

  * `PORT`: Port where the Fiber server will listen (default: `8080`).
  * `REDIS_ADDR`: Address and port of your Redis server (e.g., `localhost:6379` for Docker Compose).
  * `ALCHEMY_URL`: Your Alchemy API key URL (e.g., `https://eth-mainnet.alchemyapi.io/v2/YOUR_API_KEY`). **Required for Ethereum functionality\!**
  * `INFURA_URL`: Your Infura API key URL (e.g., `https://mainnet.infura.io/v3/YOUR_API_KEY`).
  * `QUICKNODE_URL`: Your QuickNode API key URL (e.g., `https://aged-spring-lake.discover.quiknode.pro/YOUR_API_KEY/`).

Example `.env`:

```
PORT=8080
REDIS_ADDR=redis-service:6379
ALCHEMY_URL=
INFURA_URL=
QUICKNODE_URL=
```

## 🧪 Testing

To run the tests, which include integration tests using **Testcontainers** to provision a temporary Redis instance, ensure that **Docker is running** on your machine.

```bash
make test
```

This will execute all unit and integration tests in the project.

## 🖥️ API Endpoints

All endpoints are prefixed with `/api/v1/`.

### Ethereum

  * **`GET /api/v1/eth/balance/:address`**
      * Retrieves the ETH balance of an address, with caching.
      * `:address` must be a valid Ethereum address (e.g., `0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2`).
      * Example: `http://localhost:8080/api/v1/eth/balance/0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2`

-----

## 🛑 Graceful Shutdown

The application is configured for graceful shutdown. Upon receiving `SIGINT` (Ctrl+C) or `SIGTERM` (used by orchestrators like Kubernetes) signals, it will attempt to finish ongoing requests for up to 30 seconds before fully shutting down, minimizing service interruptions.

## 📈 Observability (Logs)

Logs are generated in **structured JSON format** using `log/slog`, facilitating ingestion and analysis by monitoring and log aggregation tools (ELK Stack, Grafana Loki, Splunk, etc.).

Example HTTP request log:

```json
{"time":"2025-07-15T21:26:46.701379+01:00","level":"INFO","source":{"function":"main.LoggerMiddleware","file":"/path/to/cmd/main.go","line":200},"msg":"HTTP Request","method":"GET","path":"/api/v1/get","status":200,"ip":"127.0.0.1","latency":"1.234ms","user_agent":"Mozilla/5.0","request_id":"","error":null}
```

## 🔐 Security

  * **Helmet Middleware**: Adds HTTP headers like `X-Content-Type-Options`, `X-Frame-Options`, `Strict-Transport-Security`, etc.
  * **CORS**: Configured to allow all origins in development (`*`), but **must be restricted in production** to allowed domains (`AllowOrigins: "https://yourdomain.com"`).
  * **Rate Limiting**: Protects against brute-force attacks and overloading.

