package eth

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type InfuraProvider struct {
	*baseProvider
}

var _ EthNodeProvider = (*InfuraProvider)(nil)

func NewInfuraProvider(url string) (*InfuraProvider, error) {
	bp, err := newBaseProvider("Infura", url)
	if err != nil {
		return nil, err
	}
	return &InfuraProvider{bp}, nil
}

func (i *InfuraProvider) GetBalance(ctx context.Context, address common.Address) (*big.Int, *BlockInfo, error) {
	return i.baseProvider.GetBalance(ctx, address)
}
