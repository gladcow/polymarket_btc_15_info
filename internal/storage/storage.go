package storage

import (
	"context"
	"polymarket_btc_15_info/internal/models"
	"time"
)

type Storage interface {
	BeginTx() error
	CommitTx() error
	RollbackTx() error

	CreateMarket(ctx context.Context, info models.MarketInfo) error
	GetMarket(ctx context.Context, id string) (models.MarketInfo, error)
	GetMarketByTime(ctx context.Context, marketTime time.Time) (models.MarketInfo, error)
	UpdateMarket(ctx context.Context, info models.MarketInfo) error
	DeleteMarket(ctx context.Context, id string) error

	AddMarketPrices(ctx context.Context, prices models.MarketPrices) error
	GetMarketPrices(ctx context.Context, marketId string, pageOffset uint64, pageLen uint64) ([]models.MarketPrices, error)
	DeleteMarketPrices(ctx context.Context, marketId uint64) error

	Close() error
}
