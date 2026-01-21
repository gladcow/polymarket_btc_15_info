package storage

import (
	"context"
	"fmt"
	"polymarket_btc_15_info/internal/models"
	"strconv"
	"sync"
	"time"
)

type TestStorage struct {
	lock        sync.Mutex
	Markets     []models.MarketInfo
	Prices      []models.MarketPrices
	MaxPricesId uint64
	dataCopy    *TestStorage
}

func maxPricesId(prices []models.MarketPrices) uint64 {
	res := uint64(0)
	for _, p := range prices {
		if p.Id > res {
			res = p.Id
		}
	}
	return res
}

func NewTestStorage(markets []models.MarketInfo, prices []models.MarketPrices) *TestStorage {
	return &TestStorage{
		Markets:     markets,
		Prices:      prices,
		MaxPricesId: maxPricesId(prices),
	}
}

func (t *TestStorage) BeginTx() error {
	t.lock.Lock()
	defer t.lock.Unlock()
	if t.dataCopy != nil {
		return fmt.Errorf("transaction is open already")
	}
	t.dataCopy = &TestStorage{
		Markets:     t.Markets,
		Prices:      t.Prices,
		MaxPricesId: t.MaxPricesId,
	}
	return nil
}

func (t *TestStorage) CommitTx() error {
	t.lock.Lock()
	defer t.lock.Unlock()
	if t.dataCopy == nil {
		return fmt.Errorf("transaction is closed already")
	}
	t.dataCopy = nil
	return nil
}

func (t *TestStorage) RollbackTx() error {
	t.lock.Lock()
	defer t.lock.Unlock()
	if t.dataCopy == nil {
		return fmt.Errorf("transaction is closed already")
	}
	t.Markets = t.dataCopy.Markets
	t.Prices = t.dataCopy.Prices
	t.MaxPricesId = t.dataCopy.MaxPricesId
	t.dataCopy = nil
	return nil
}

func (t *TestStorage) Close() error {
	return nil
}

func (t *TestStorage) CreateMarket(ctx context.Context, info models.MarketInfo) error {
	_ = ctx
	t.lock.Lock()
	defer t.lock.Unlock()
	for _, market := range t.Markets {
		if market.Id == info.Id {
			return fmt.Errorf("market already exists")
		}
	}
	t.Markets = append(t.Markets, info)
	return nil
}

func (t *TestStorage) GetMarket(ctx context.Context, id string) (models.MarketInfo, error) {
	_ = ctx
	t.lock.Lock()
	defer t.lock.Unlock()
	for _, market := range t.Markets {
		if market.Id == id {
			return market, nil
		}
	}
	return models.MarketInfo{}, fmt.Errorf("market not found")
}

func (t *TestStorage) GetMarketByTime(ctx context.Context, marketTime time.Time) (models.MarketInfo, error) {
	_ = ctx
	t.lock.Lock()
	defer t.lock.Unlock()
	for _, market := range t.Markets {
		if !marketTime.Before(time.Time(market.Started)) &&
			!marketTime.After(time.Time(market.Finished)) {
			return market, nil
		}
	}
	return models.MarketInfo{}, fmt.Errorf("market not found")
}

func (t *TestStorage) UpdateMarket(ctx context.Context, info models.MarketInfo) error {
	_ = ctx
	t.lock.Lock()
	defer t.lock.Unlock()
	for i, market := range t.Markets {
		if market.Id == info.Id {
			t.Markets[i] = info
			return nil
		}
	}
	return fmt.Errorf("market not found")
}

func (t *TestStorage) DeleteMarket(ctx context.Context, id string) error {
	_ = ctx
	t.lock.Lock()
	defer t.lock.Unlock()
	for i, market := range t.Markets {
		if market.Id == id {
			t.Markets = append(t.Markets[:i], t.Markets[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("market not found")
}

func (t *TestStorage) AddMarketPrices(ctx context.Context, prices models.MarketPrices) error {
	_ = ctx
	t.lock.Lock()
	defer t.lock.Unlock()
	if prices.Id == 0 {
		t.MaxPricesId++
		prices.Id = t.MaxPricesId
	} else if prices.Id > t.MaxPricesId {
		t.MaxPricesId = prices.Id
	}
	t.Prices = append(t.Prices, prices)
	return nil
}

func (t *TestStorage) GetMarketPrices(ctx context.Context, marketId string, pageOffset uint64, pageLen uint64) ([]models.MarketPrices, error) {
	_ = ctx
	t.lock.Lock()
	defer t.lock.Unlock()
	filtered := make([]models.MarketPrices, 0)
	for _, price := range t.Prices {
		if price.MarketId == marketId {
			filtered = append(filtered, price)
		}
	}
	if pageLen == 0 || pageOffset >= uint64(len(filtered)) {
		return []models.MarketPrices{}, nil
	}
	start := int(pageOffset)
	end := start + int(pageLen)
	if end > len(filtered) {
		end = len(filtered)
	}
	return append([]models.MarketPrices{}, filtered[start:end]...), nil
}

func (t *TestStorage) DeleteMarketPrices(ctx context.Context, marketId uint64) error {
	_ = ctx
	t.lock.Lock()
	defer t.lock.Unlock()
	idStr := strconv.FormatUint(marketId, 10)
	filtered := t.Prices[:0]
	for _, price := range t.Prices {
		if price.MarketId != idStr {
			filtered = append(filtered, price)
		}
	}
	t.Prices = filtered
	return nil
}
