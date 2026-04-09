package cache_test

import (
	"context"
	"ethereum-proxy/app/cache"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type RedisCacheTestSuite struct {
	suite.Suite
	redisContainer testcontainers.Container
	cacheRepo      cache.CacheRepository
	ctx            context.Context
}

func (s *RedisCacheTestSuite) SetupSuite() {
	s.ctx = context.Background()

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

	s.cacheRepo, err = cache.NewRedisCache(redisAddr)
	s.Require().NoError(err)
}

func (s *RedisCacheTestSuite) TearDownSuite() {
	if s.redisContainer != nil {
		s.Require().NoError(s.redisContainer.Terminate(s.ctx))
	}
}

func (s *RedisCacheTestSuite) TestSetGet() {
	key := "testKey"
	value := "testValue"

	err := s.cacheRepo.Set(s.ctx, key, value, 0)
	s.Require().NoError(err)

	retrievedValue, err := s.cacheRepo.Get(s.ctx, key)
	s.Require().NoError(err)
	s.Equal(value, retrievedValue)

	nonExistentValue, err := s.cacheRepo.Get(s.ctx, "nonExistentKey")
	s.Require().NoError(err)
	s.Empty(nonExistentValue)
}

func (s *RedisCacheTestSuite) TestSetWithExpiration() {
	key := "expiringKey"
	value := "expiringValue"
	expirationSeconds := 1

	err := s.cacheRepo.Set(s.ctx, key, value, expirationSeconds)
	s.Require().NoError(err)

	retrievedValue, err := s.cacheRepo.Get(s.ctx, key)
	s.Require().NoError(err)
	s.Equal(value, retrievedValue)

	time.Sleep(time.Duration(expirationSeconds+1) * time.Second)

	retrievedValueAfterExpiration, err := s.cacheRepo.Get(s.ctx, key)
	s.Require().NoError(err)
	s.Empty(retrievedValueAfterExpiration)
}

func TestRedisCacheSuite(t *testing.T) {
	suite.Run(t, new(RedisCacheTestSuite))
}
