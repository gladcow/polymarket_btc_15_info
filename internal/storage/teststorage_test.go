package storage

import (
	"polymarket_btc_15_info/internal/models"
	"testing"
)

func TestTestStorage_test(t *testing.T) {
	testStorage = NewTestStorage([]models.MarketInfo{}, []models.MarketPrices{})
	t.Run("Markets", testMarkets)
	t.Run("Prices", testPrices)
}
