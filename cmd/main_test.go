package main

import (
	"context"
	"encoding/json"
	"ethereum-proxy/app/cache"
	"ethereum-proxy/app/eth"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type MockEthereumClient struct {
	mock.Mock
}

func (m *MockEthereumClient) GetBalance(ctx context.Context, address string) (*eth.GetBalanceResult, error) {
	args := m.Called(ctx, address)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*eth.GetBalanceResult), args.Error(1)
}

type MockCacheRepository struct {
	mock.Mock
}

func (m *MockCacheRepository) Set(ctx context.Context, key string, value string, expirationSeconds int) error {
	args := m.Called(ctx, key, value, expirationSeconds)
	return args.Error(0)
}

func (m *MockCacheRepository) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

type MainTestSuite struct {
	suite.Suite
	redisContainer    testcontainers.Container
	ctx               context.Context
	app               *fiber.App
	mockEthClient     *MockEthereumClient
	realCacheRepo     cache.CacheRepository
	originalSlogLevel slog.Level
	handlers          *AppHandlers
}

func (s *MainTestSuite) SetupSuite() {
	s.ctx = context.Background()

	s.originalSlogLevel = slog.LevelInfo

	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError})))

	req := testcontainers.ContainerRequest{
		Image:        "redis:latest",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForLog("Ready to accept connections"),
	}
	redisC, err := testcontainers.GenericContainer(s.ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	s.Require().NoError(err)
	s.redisContainer = redisC

	host, err := redisC.Host(s.ctx)
	s.Require().NoError(err)
	port, err := redisC.MappedPort(s.ctx, "6379")
	s.Require().NoError(err)
	redisAddr := fmt.Sprintf("%s:%s", host, port.Port())

	s.realCacheRepo, err = cache.NewRedisCache(redisAddr)
	s.Require().NoError(err)

	s.mockEthClient = new(MockEthereumClient)

	s.handlers = newAppHandlers(s.realCacheRepo, s.mockEthClient)

	s.app = fiber.New()

	s.app.Use(loggerMiddleware)
	s.app.Use(recover.New())
	s.app.Use(cors.New(cors.Config{AllowOrigins: "*"}))
	s.app.Use(helmet.New())
	s.app.Use(limiter.New(limiter.Config{Max: 5, Expiration: 10 * time.Second}))

	api := s.app.Group("/api/" + APIVersion)
	api.Get("/eth/balance/:address", s.handlers.getEthBalanceHandler)
}

func (s *MainTestSuite) TearDownSuite() {
	if s.redisContainer != nil {
		s.Require().NoError(s.redisContainer.Terminate(s.ctx))
	}

	s.app.Shutdown()

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: s.originalSlogLevel, AddSource: true})))
}

func (s *MainTestSuite) TestGetEthBalanceEndpoint_CacheHit() {
	testAddress := "0x1111111111111111111111111111111111111111"
	expectedBalance := big.NewInt(2000000000000000000)
	expectedBlockNum := big.NewInt(54321)
	expectedBlockHash := "0xcafedeadbeefcafedeadbeefcafedeadbeefcafedeadbeefcafedeadbeefcafedeadbeefc"
	expectedProvider := "CachedProvider"

	cachedResult := eth.GetBalanceResult{
		Balance:   expectedBalance,
		BlockInfo: eth.BlockInfo{Number: expectedBlockNum, Hash: expectedBlockHash},
		Provider:  expectedProvider,
	}
	cachedResultBytes, err := json.Marshal(cachedResult)
	s.Require().NoError(err)
	s.Require().NoError(s.realCacheRepo.Set(s.ctx, fmt.Sprintf("eth_balance:%s", testAddress), string(cachedResultBytes), CacheTTLSeconds))

	s.mockEthClient.AssertNotCalled(s.T(), "GetBalance", mock.Anything, testAddress)

	req, err := s.app.Test(httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/%s/eth/balance/%s", APIVersion, testAddress), nil))
	s.Require().NoError(err)
	s.Equal(fiber.StatusOK, req.StatusCode)

	body, err := io.ReadAll(req.Body)
	s.Require().NoError(err)

	var result map[string]any
	err = json.Unmarshal(body, &result)
	s.Require().NoError(err)

	s.Equal(expectedBalance.String(), result["balance"])
	s.Equal(float64(expectedBlockNum.Int64()), result["blockInfo"].(map[string]any)["Number"])
	s.Equal(expectedBlockHash, result["blockInfo"].(map[string]any)["Hash"])
	s.Equal(expectedProvider, result["provider"])
	s.Equal(testAddress, result["address"])
	s.True(result["cached"].(bool), "The response should indicate it came from cache")

	s.mockEthClient.AssertNotCalled(s.T(), "GetBalance", mock.Anything, testAddress)
}

func (s *MainTestSuite) TestGetEthBalanceEndpoint_CacheMissThenLiveCall() {
	testAddress := "0x2222222222222222222222222222222222222222"
	liveBalance := big.NewInt(3000000000000000000)
	liveBlockNum := big.NewInt(67890)
	liveBlockHash := "0xdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefd"
	liveProvider := "LiveProvider"

	s.Require().NoError(s.realCacheRepo.Set(s.ctx, fmt.Sprintf("eth_balance:%s", testAddress), "", 0))

	s.mockEthClient.On("GetBalance", mock.Anything, testAddress).Return(
		&eth.GetBalanceResult{
			Balance:   liveBalance,
			BlockInfo: eth.BlockInfo{Number: liveBlockNum, Hash: liveBlockHash},
			Provider:  liveProvider,
		}, nil).Once()

	req, err := s.app.Test(httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/%s/eth/balance/%s", APIVersion, testAddress), nil))
	s.Require().NoError(err)
	s.Equal(fiber.StatusOK, req.StatusCode)

	body, err := io.ReadAll(req.Body)
	s.Require().NoError(err)

	var result map[string]any
	err = json.Unmarshal(body, &result)
	s.Require().NoError(err)

	s.Equal(liveBalance.String(), result["balance"])
	s.Equal(float64(liveBlockNum.Int64()), result["blockInfo"].(map[string]any)["Number"])
	s.Equal(liveBlockHash, result["blockInfo"].(map[string]any)["Hash"])
	s.Equal(liveProvider, result["provider"])
	s.Equal(testAddress, result["address"])
	s.False(result["cached"].(bool), "The response should indicate it came from the live call")

	s.mockEthClient.AssertExpectations(s.T())

	cachedResultStr, err := s.realCacheRepo.Get(s.ctx, fmt.Sprintf("eth_balance:%s", testAddress))
	s.Require().NoError(err)
	s.NotEmpty(cachedResultStr)
	var cachedAfterCall eth.GetBalanceResult
	err = json.Unmarshal([]byte(cachedResultStr), &cachedAfterCall)
	s.Require().NoError(err)
	s.Equal(liveBalance.String(), cachedAfterCall.Balance.String())
	s.Equal(liveProvider, cachedAfterCall.Provider)
}

func (s *MainTestSuite) TestGetEthBalanceEndpoint_LiveCallOnErrorFromCache() {
	testAddress := "0x3333333333333333333333333333333333333333"
	liveBalance := big.NewInt(4000000000000000000)
	liveBlockNum := big.NewInt(99999)
	liveProvider := "ErrorFallbackProvider"

	mockCacheRepo := new(MockCacheRepository)

	mockCacheRepo.On("Get", mock.Anything, fmt.Sprintf("eth_balance:%s", testAddress)).Return("", fmt.Errorf("simulated cache error")).Once()
	s.mockEthClient.On("GetBalance", mock.Anything, testAddress).Return(
		&eth.GetBalanceResult{
			Balance:   liveBalance,
			BlockInfo: eth.BlockInfo{Number: liveBlockNum},
			Provider:  liveProvider,
		}, nil).Once()

	req, err := s.app.Test(httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/%s/eth/balance/%s", APIVersion, testAddress), nil))
	s.Require().NoError(err)
	s.Equal(fiber.StatusOK, req.StatusCode)

	body, err := io.ReadAll(req.Body)
	s.Require().NoError(err)

	var result map[string]any
	err = json.Unmarshal(body, &result)
	s.Require().NoError(err)

	s.Equal(liveBalance.String(), result["balance"])
	s.False(result["cached"].(bool), "The response should indicate it came from the live call")
}

func TestMainTestSuite(t *testing.T) {
	suite.Run(t, new(MainTestSuite))
}
