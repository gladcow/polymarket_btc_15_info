package storage

import (
	"context"
	"testing"
	"time"

	"polymarket_btc_15_info/internal/models"

	"github.com/stretchr/testify/require"
)

var testStorage Storage

func testMarkets(t *testing.T) {
	ctx := context.Background()
	baseTime := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	market := models.MarketInfo{
		Id:          "market-test-1",
		Started:     models.FixedTime(baseTime.UTC()),
		Finished:    models.FixedTime(baseTime.Add(15 * time.Minute).UTC()),
		UpTokenId:   "up-token",
		DownTokenId: "down-token",
		Resolved:    false,
		Winner:      "",
	}

	_ = testStorage.DeleteMarket(ctx, market.Id)

	require.NoError(t, testStorage.CreateMarket(ctx, market))

	stored, err := testStorage.GetMarket(ctx, market.Id)
	require.NoError(t, err)
	require.Equal(t, market, stored)

	byTime, err := testStorage.GetMarketByTime(ctx, baseTime.Add(2*time.Minute))
	require.NoError(t, err)
	require.Equal(t, market.Id, byTime.Id)

	updated := market
	updated.Resolved = true
	updated.Winner = "up-token"
	require.NoError(t, testStorage.UpdateMarket(ctx, updated))

	stored, err = testStorage.GetMarket(ctx, market.Id)
	require.NoError(t, err)
	require.Equal(t, updated, stored)

	require.NoError(t, testStorage.DeleteMarket(ctx, market.Id))

	_, err = testStorage.GetMarket(ctx, market.Id)
	require.Error(t, err)
}

func testPrices(t *testing.T) {
	ctx := context.Background()
	baseTime := time.Date(2025, 2, 3, 4, 5, 6, 0, time.UTC)
	marketId := "101"

	_ = testStorage.DeleteMarketPrices(ctx, 101)
	_ = testStorage.DeleteMarket(ctx, marketId)

	market := models.MarketInfo{
		Id:          marketId,
		Started:     models.FixedTime(baseTime.UTC()),
		Finished:    models.FixedTime(baseTime.Add(15 * time.Minute).UTC()),
		UpTokenId:   "token-up",
		DownTokenId: "token-down",
		Resolved:    false,
		Winner:      "",
	}
	require.NoError(t, testStorage.CreateMarket(ctx, market))

	price1 := models.MarketPrices{
		MarketId:          marketId,
		QueryTime:         models.FixedTime(baseTime.Add(1 * time.Minute).UTC()),
		BestUpSellPrice:   0.45,
		BestUpSellSize:    1.2,
		BestUpBuyPrice:    0.44,
		BestUpBuySize:     1.1,
		BestDownSellPrice: 0.55,
		BestDownSellSize:  2.1,
		BestDownBuyPrice:  0.56,
		BestDownBuySize:   2.2,
	}
	price2 := models.MarketPrices{
		MarketId:          marketId,
		QueryTime:         models.FixedTime(baseTime.Add(2 * time.Minute).UTC()),
		BestUpSellPrice:   0.46,
		BestUpSellSize:    1.3,
		BestUpBuyPrice:    0.45,
		BestUpBuySize:     1.0,
		BestDownSellPrice: 0.54,
		BestDownSellSize:  2.0,
		BestDownBuyPrice:  0.55,
		BestDownBuySize:   2.3,
	}
	price3 := models.MarketPrices{
		MarketId:          marketId,
		QueryTime:         models.FixedTime(baseTime.Add(3 * time.Minute).UTC()),
		BestUpSellPrice:   0.47,
		BestUpSellSize:    1.4,
		BestUpBuyPrice:    0.46,
		BestUpBuySize:     1.5,
		BestDownSellPrice: 0.53,
		BestDownSellSize:  2.4,
		BestDownBuyPrice:  0.54,
		BestDownBuySize:   2.5,
	}

	require.NoError(t, testStorage.AddMarketPrices(ctx, price1))
	require.NoError(t, testStorage.AddMarketPrices(ctx, price2))
	require.NoError(t, testStorage.AddMarketPrices(ctx, price3))

	page1, err := testStorage.GetMarketPrices(ctx, marketId, 0, 2)
	require.NoError(t, err)
	require.Len(t, page1, 2)
	assertPriceMatches(t, price1, page1[0])
	assertPriceMatches(t, price2, page1[1])

	page2, err := testStorage.GetMarketPrices(ctx, marketId, 2, 2)
	require.NoError(t, err)
	require.Len(t, page2, 1)
	assertPriceMatches(t, price3, page2[0])

	require.NoError(t, testStorage.DeleteMarketPrices(ctx, 101))

	prices, err := testStorage.GetMarketPrices(ctx, marketId, 0, 10)
	require.NoError(t, err)
	require.Empty(t, prices)

	require.NoError(t, testStorage.DeleteMarket(ctx, marketId))
}

func assertPriceMatches(t *testing.T, expected models.MarketPrices, actual models.MarketPrices) {
	require.Equal(t, expected.MarketId, actual.MarketId)
	require.WithinDuration(t, time.Time(expected.QueryTime), time.Time(actual.QueryTime), time.Second)
	require.InDelta(t, expected.BestUpSellPrice, actual.BestUpSellPrice, 1e-9)
	require.InDelta(t, expected.BestUpSellSize, actual.BestUpSellSize, 1e-9)
	require.InDelta(t, expected.BestUpBuyPrice, actual.BestUpBuyPrice, 1e-9)
	require.InDelta(t, expected.BestUpBuySize, actual.BestUpBuySize, 1e-9)
	require.InDelta(t, expected.BestDownSellPrice, actual.BestDownSellPrice, 1e-9)
	require.InDelta(t, expected.BestDownSellSize, actual.BestDownSellSize, 1e-9)
	require.InDelta(t, expected.BestDownBuyPrice, actual.BestDownBuyPrice, 1e-9)
	require.InDelta(t, expected.BestDownBuySize, actual.BestDownBuySize, 1e-9)
}
