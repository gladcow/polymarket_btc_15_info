// Copyright 2025 gladcow
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package polymarket

import (
	"context"
	"log"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

const TOP_ADDRESS_COUNT = 10

type addressCount struct {
	address common.Address
	count   int
}

type Service struct {
	client              *ethclient.Client
	signer              types.Signer
	requestInterval     time.Duration
	resetIntervalBlocks uint64
	addressCounts       map[common.Address]int
	addresses           [TOP_ADDRESS_COUNT]addressCount
	startBlock          uint64
	currentBlock        uint64
	lastUpdateBlock     uint64
}

func NewService(
	rpcUrl string,
	chainID *big.Int,
	interval time.Duration,
	resetIntervalBlocks uint64,
) (*Service, error) {
	client, err := ethclient.Dial(rpcUrl)
	if err != nil {
		return nil, err
	}
	return &Service{
		client:              client,
		signer:              types.LatestSignerForChainID(chainID),
		requestInterval:     interval,
		resetIntervalBlocks: resetIntervalBlocks,
		addressCounts:       make(map[common.Address]int),
	}, nil
}

func (s *Service) Start(ctx context.Context) error {
	blockNumber, err := s.client.BlockNumber(ctx)
	if err != nil {
		return err
	}
	log.Printf("Start block number: %v", blockNumber)
	s.startBlock = blockNumber
	s.currentBlock = blockNumber

	ticker := time.NewTicker(s.requestInterval)
	defer ticker.Stop()
	if err := s.request(ctx); err != nil {
		log.Printf("Request failed: %v", err)
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := s.request(ctx); err != nil {
				log.Printf("Request failed: %v", err)
			}
		}
	}
}

func (s *Service) Close() {
	s.client.Close()
}

// AddressInfo represents an address with its count
type AddressInfo struct {
	Address string
	Count   int
}

// GetAddresses returns the top addresses with their counts
func (s *Service) GetAddresses() ([]AddressInfo, uint64, uint64) {
	result := make([]AddressInfo, 0, TOP_ADDRESS_COUNT)
	for i := 0; i < TOP_ADDRESS_COUNT; i++ {
		if s.addresses[i].address != (common.Address{}) {
			result = append(result, AddressInfo{
				Address: s.addresses[i].address.String(),
				Count:   s.addresses[i].count,
			})
		}
	}
	return result, s.lastUpdateBlock, s.startBlock
}

// GetResetIntervalBlocks returns the configured reset interval in blocks
func (s *Service) GetResetIntervalBlocks() uint64 {
	return s.resetIntervalBlocks
}

func (s *Service) request(ctx context.Context) error {

	return nil
}
