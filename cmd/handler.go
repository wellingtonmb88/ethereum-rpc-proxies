package main

import (
	"encoding/json"
	"ethereum-proxy/app/eth"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

func (h *AppHandlers) getEthBalanceHandler(c *fiber.Ctx) error {
	address := c.Params("address")
	if address == "" {
		appLogger.Warn("Attempt to fetch ETH balance without address")
		return c.Status(fiber.StatusBadRequest).SendString("Ethereum address is required")
	}

	cacheKey := fmt.Sprintf("eth_balance:%s", address)
	var result eth.GetBalanceResult

	cachedResultStr, err := h.cacheRepo.Get(c.Context(), cacheKey)
	if err != nil {
		appLogger.Error("Error fetching ETH balance from cache", slog.String("address", address), slog.Any("error", err), slog.String("action", "fallback_to_rpc"))
		cacheMisses.Inc()
	} else if cachedResultStr != "" {
		err = json.Unmarshal([]byte(cachedResultStr), &result)
		if err == nil {
			appLogger.Info("Returning ETH balance from cache",
				slog.String("address", address),
				slog.String("provider", result.Provider),
				slog.String("block_number", result.BlockInfo.Number.String()),
				slog.Bool("cached", true),
			)
			cacheHits.Inc()
			return c.JSON(fiber.Map{
				"balance":   result.Balance.String(),
				"blockInfo": result.BlockInfo,
				"provider":  result.Provider,
				"address":   address,
				"cached":    true,
			})
		}
		appLogger.Error("Error unmarshalling ETH balance from cache", slog.String("address", address), slog.Any("error", err), slog.String("action", "fallback_to_rpc"))
		cacheMisses.Inc()
	}

	liveResult, err := h.ethService.GetBalance(c.Context(), address)
	if err != nil {
		appLogger.Error("Error fetching ETH balance from service", slog.String("address", address), slog.Any("error", err))
		return c.Status(fiber.StatusInternalServerError).SendString(fmt.Sprintf("Error fetching Ethereum balance: %v", err))
	}

	resultBytes, err := json.Marshal(liveResult)
	if err != nil {
		appLogger.Warn("Error marshalling ETH result for cache", slog.String("address", address), slog.Any("error", err))
	} else {
		setErr := h.cacheRepo.Set(c.Context(), cacheKey, string(resultBytes), CacheTTLSeconds)
		if setErr != nil {
			appLogger.Warn("Error saving ETH balance to Redis cache", slog.String("address", address), slog.Any("error", setErr))
		} else {
			appLogger.Info("ETH balance saved to cache",
				slog.String("address", address),
				slog.Int("ttl_seconds", CacheTTLSeconds),
				slog.String("provider", liveResult.Provider),
				slog.String("block_number", liveResult.BlockInfo.Number.String()),
				slog.Bool("cached", false),
			)
		}
	}

	return c.JSON(fiber.Map{
		"balance":   liveResult.Balance.String(),
		"blockInfo": liveResult.BlockInfo,
		"provider":  liveResult.Provider,
		"address":   address,
		"cached":    false,
	})
}
