package eth

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

type EthService struct {
	providers []EthNodeProvider
	timeout   time.Duration
}

var _ EthereumClient = (*EthService)(nil)

func NewEthService(providers []EthNodeProvider, timeout time.Duration) *EthService {
	return &EthService{
		providers: providers,
		timeout:   timeout,
	}
}

func (s *EthService) GetBalance(ctx context.Context, address string) (*GetBalanceResult, error) {
	if !common.IsHexAddress(address) {
		return nil, fmt.Errorf("invalid Ethereum address: %s", address)
	}
	ethAddress := common.HexToAddress(address)

	callCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	resultsChan := make(chan *GetBalanceResult, len(s.providers))
	errsChan := make(chan error, len(s.providers))
	var wg sync.WaitGroup

	if len(s.providers) == 0 {
		return nil, fmt.Errorf("no Ethereum provider configured")
	}

	for _, provider := range s.providers {
		wg.Add(1)
		go func(p EthNodeProvider) {
			defer wg.Done()
			balance, blockInfo, err := p.GetBalance(callCtx, ethAddress)
			if err != nil {
				log.Printf("Provider error %s: %v", p.Name(), err)
				errsChan <- err
				return
			}
			resultsChan <- &GetBalanceResult{
				Balance:   balance,
				BlockInfo: *blockInfo,
				Provider:  p.Name(),
			}
		}(provider)
	}

	go func() {
		wg.Wait()
		close(resultsChan)
		close(errsChan)
	}()

	var bestResult *GetBalanceResult
	var allErrors []error

	for {
		select {
		case res, ok := <-resultsChan:
			if !ok {
				resultsChan = nil
				continue
			}
			if bestResult == nil || res.BlockInfo.Number.Cmp(bestResult.BlockInfo.Number) > 0 {
				bestResult = res
			}
		case err, ok := <-errsChan:
			if !ok {
				errsChan = nil
				continue
			}
			allErrors = append(allErrors, err)
		case <-callCtx.Done():
			if callCtx.Err() == context.DeadlineExceeded {
				log.Println("Timeout while fetching Ethereum blockchain balance.")
				if bestResult != nil {
					return bestResult, nil
				}
				return nil, fmt.Errorf("timeout after %v while fetching blockchain balance", s.timeout)
			}
			if bestResult != nil {
				return bestResult, nil
			}
			return nil, fmt.Errorf("ethereum call context cancelled: %w", callCtx.Err())
		}
		if resultsChan == nil && errsChan == nil {
			break
		}
	}

	if bestResult != nil {
		return bestResult, nil
	}

	if len(allErrors) > 0 {
		return nil, fmt.Errorf("failed to fetch blockchain balance from all providers: %v", allErrors)
	}

	return nil, fmt.Errorf("unexpected failure: no result and no error recorded")
}
