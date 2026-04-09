package eth

import (
	"context"
	"math/big"
)

type BlockInfo struct {
	Number *big.Int
	Hash   string
}

type GetBalanceResult struct {
	Balance   *big.Int
	BlockInfo BlockInfo
	Provider  string
}

type EthereumClient interface {
	GetBalance(ctx context.Context, address string) (*GetBalanceResult, error)
}
