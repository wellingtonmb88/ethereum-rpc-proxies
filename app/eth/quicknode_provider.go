package eth

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type QuickNodeProvider struct {
	*baseProvider
}

var _ EthNodeProvider = (*QuickNodeProvider)(nil)

func NewQuickNodeProvider(url string) (*QuickNodeProvider, error) {
	bp, err := newBaseProvider("QuickNode", url)
	if err != nil {
		return nil, err
	}
	return &QuickNodeProvider{bp}, nil
}

func (q *QuickNodeProvider) GetBalance(ctx context.Context, address common.Address) (*big.Int, *BlockInfo, error) {
	return q.baseProvider.GetBalance(ctx, address)
}
