package eth

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

type EthNodeProvider interface {
	Name() string
	GetBalance(ctx context.Context, address common.Address) (*big.Int, *BlockInfo, error)
}

type baseProvider struct {
	name   string
	url    string
	client *ethclient.Client
}

var _ EthNodeProvider = (*baseProvider)(nil)

func newBaseProvider(name, url string) (*baseProvider, error) {
	client, err := ethclient.DialContext(context.Background(), url)
	if err != nil {
		return nil, fmt.Errorf("error connecting to eth client %s: %w", name, err)
	}
	return &baseProvider{
		name:   name,
		url:    url,
		client: client,
	}, nil
}

func (b *baseProvider) Name() string {
	return b.name
}

func (b *baseProvider) GetBalance(ctx context.Context, address common.Address) (*big.Int, *BlockInfo, error) {
	balance, err := b.client.BalanceAt(ctx, address, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: failed to get balance for %s: %w", b.name, address.Hex(), err)
	}

	header, err := b.client.HeaderByNumber(ctx, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: failed to get block header: %w", b.name, err)
	}

	blockInfo := BlockInfo{
		Number: header.Number,
		Hash:   header.Hash().Hex(),
	}

	return balance, &blockInfo, nil
}
