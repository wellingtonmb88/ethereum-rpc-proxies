package eth

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type AlchemyProvider struct {
	*baseProvider
}

var _ EthNodeProvider = (*AlchemyProvider)(nil)

func NewAlchemyProvider(url string) (*AlchemyProvider, error) {
	bp, err := newBaseProvider("Alchemy", url)
	if err != nil {
		return nil, err
	}
	return &AlchemyProvider{bp}, nil
}

func (a *AlchemyProvider) GetBalance(ctx context.Context, address common.Address) (*big.Int, *BlockInfo, error) {
	return a.baseProvider.GetBalance(ctx, address)
}
