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
	"fmt"
	"polymarket_btc_15_info/internal/models"
	"polymarket_btc_15_info/internal/storage"
	"time"

	"polymarket_btc_15_info/internal/logger"

	"go.uber.org/zap"
)

type Service struct {
	requestInterval time.Duration
	slotStart       time.Time
	currentInfo     *models.MarketInfo
	prevSlotStart   time.Time
	prevInfo        *models.MarketInfo
	source          *MarketSource
	db              storage.Storage
}

func NewService(
	interval time.Duration,
	source *MarketSource,
	db storage.Storage,
) (*Service, error) {
	return &Service{
		requestInterval: interval,
		source:          source,
		db:              db,
	}, nil
}

func (s *Service) initSlots(ctx context.Context) error {
	logger.Log.Info("initializing market slots")
	s.slotStart = getCurrentSlotStart()
	info, err := s.source.Info(s.slotStart)
	if err != nil {
		logger.Log.Warn("failed to fetch current slot info", zap.Time("slot_start", s.slotStart), zap.Error(err))
		return err
	}
	s.currentInfo = info
	err = s.db.CreateMarket(ctx, *s.currentInfo)
	if err != nil {
		logger.Log.Warn("failed to save current market", zap.String("market_id", s.currentInfo.Id), zap.Error(err))
		return err
	}
	s.prevSlotStart = getPrevSlotStart(s.slotStart)
	info, err = s.source.Info(s.slotStart)
	if err != nil {
		logger.Log.Warn("failed to fetch slot info", zap.Time("slot_start", s.slotStart), zap.Error(err))
		return err
	}
	s.prevInfo = info
	logger.Log.Info(
		"initialized market slots",
		zap.String("current_market_id", s.currentInfo.Id),
		zap.Time("current_slot_start", s.slotStart),
		zap.Time("prev_slot_start", s.prevSlotStart),
	)
	return nil
}

func (s *Service) Start(ctx context.Context) error {
	err := s.initSlots(ctx)
	if err != nil {
		return err
	}
	ticker := time.NewTicker(s.requestInterval)
	defer ticker.Stop()
	logger.Log.Info("starting market polling", zap.Duration("interval", s.requestInterval))
	if err := s.request(ctx); err != nil {
		logger.Log.Warn("request failed", zap.Error(err))
	}
	for {
		select {
		case <-ctx.Done():
			logger.Log.Info("service context cancelled")
			return ctx.Err()
		case <-ticker.C:
			if err := s.request(ctx); err != nil {
				logger.Log.Warn("request failed", zap.Error(err))
			}
		}
	}
}

func (s *Service) Close() {
}

func (s *Service) request(ctx context.Context) error {
	if !slotIsActive(s.slotStart) {
		logger.Log.Info("slot is complete, reinitializing", zap.Time("slot_start", s.slotStart))
		err := s.initSlots(ctx)
		if err != nil {
			return err
		}
	}
	// Get current prices
	up_prices, err := s.source.GetPrices(s.currentInfo.UpTokenId)
	if err != nil {
		logger.Log.Warn("failed to fetch up prices", zap.String("token_id", s.currentInfo.UpTokenId), zap.Error(err))
		return err
	}
	down_prices, err := s.source.GetPrices(s.currentInfo.DownTokenId)
	if err != nil {
		logger.Log.Warn("failed to fetch down prices", zap.String("token_id", s.currentInfo.DownTokenId), zap.Error(err))
		return err
	}
	var prices models.MarketPrices
	prices.MarketId = s.currentInfo.Id
	if len(up_prices.BuyOrders) > 0 {
		prices.BestUpBuyPrice = up_prices.BuyOrders[0].Price
		prices.BestUpBuySize = up_prices.BuyOrders[0].Size
	}
	if len(up_prices.SellOrders) > 0 {
		prices.BestUpSellPrice = up_prices.SellOrders[0].Price
		prices.BestUpSellSize = up_prices.SellOrders[0].Size
	}
	if len(down_prices.BuyOrders) > 0 {
		prices.BestDownBuyPrice = down_prices.BuyOrders[0].Price
		prices.BestDownBuySize = down_prices.BuyOrders[0].Size
	}
	if len(down_prices.SellOrders) > 0 {
		prices.BestDownSellPrice = down_prices.SellOrders[0].Price
		prices.BestDownSellSize = down_prices.SellOrders[0].Size
	}
	prices.QueryTime = models.FixedTime(time.Now().UTC())
	err = s.db.AddMarketPrices(ctx, prices)
	if err != nil {
		logger.Log.Warn("failed to store market prices", zap.String("market_id", prices.MarketId), zap.Error(err))
		return err
	}
	logger.Log.Debug("stored market prices", zap.String("market_id", prices.MarketId))
	// check previous market is resolved
	if !s.prevInfo.Resolved {
		resolved, winner_idx, err := s.source.Resolved(s.prevInfo.Id)
		if err != nil {
			logger.Log.Warn("failed to check previous market resolution", zap.String("market_id", s.prevInfo.Id), zap.Error(err))
			return err
		}
		if resolved {
			s.prevInfo.Resolved = true
			if winner_idx > 1 {
				logger.Log.Warn("invalid winner index for previous market", zap.Uint8("winner_idx", winner_idx), zap.String("market_id", s.prevInfo.Id))
				return fmt.Errorf("invalid winner id %d", winner_idx)
			}
			if winner_idx == 0 {
				s.prevInfo.Winner = s.prevInfo.UpTokenId
			} else {
				s.prevInfo.Winner = s.prevInfo.DownTokenId
			}
			err = s.db.UpdateMarket(ctx, *s.prevInfo)
			if err != nil {
				logger.Log.Warn("failed to update previous market", zap.String("market_id", s.prevInfo.Id), zap.Error(err))
				return err
			}
			logger.Log.Info("previous market resolved", zap.String("market_id", s.prevInfo.Id), zap.String("winner_token_id", s.prevInfo.Winner))
		}
	}
	return nil
}
