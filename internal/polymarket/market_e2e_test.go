//go:build e2e

package polymarket

import (
	"polymarket_btc_15_info/internal/logger"
	"strings"
	"testing"
	"time"

	"polymarket_btc_15_info/internal/config"
	"polymarket_btc_15_info/internal/models"
)

func newMarketSourceForE2E(t *testing.T) *MarketSource {
	t.Helper()
	logger.Initialize("debug")
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	source, err := NewMarketSource(cfg.GammaURL, cfg.ClobApiURL, cfg.GraphQLURL)
	if err != nil {
		t.Fatalf("create market source: %v", err)
	}
	return source
}

func getMarketInfoWithTokens(t *testing.T, source *MarketSource) (time.Time, *models.MarketInfo) {
	t.Helper()
	slotStart := getCurrentSlotStart()
	for i := 0; i < 8; i++ {
		info, err := source.Info(slotStart)
		if err == nil {
			return slotStart, info
		}
		if strings.Contains(err.Error(), "no market tokens found") || strings.Contains(err.Error(), "no market condition id found") {
			t.Logf("slot %v missing tokens, trying previous slot", slotStart)
			slotStart = getPrevSlotStart(slotStart)
			continue
		}
		t.Fatalf("market info request failed: %v", err)
	}
	t.Fatalf("no suitable market found after checking previous slots")
	return time.Time{}, nil
}

func TestMarketInfoE2E(t *testing.T) {
	source := newMarketSourceForE2E(t)
	slotStart := getCurrentSlotStart()
	info, err := source.Info(slotStart)
	if err != nil {
		t.Fatalf("market info request failed: %v", err)
	}

	if info.Id == "" {
		t.Fatal("expected market id to be set")
	}
	if info.UpTokenId == "" || info.DownTokenId == "" {
		t.Fatalf("expected token ids to be set: up=%q down=%q", info.UpTokenId, info.DownTokenId)
	}
	if info.UpTokenId == info.DownTokenId {
		t.Fatalf("expected distinct token ids, got %q", info.UpTokenId)
	}

	started := time.Time(info.Started)
	finished := time.Time(info.Finished)
	if !started.Equal(slotStart.UTC()) {
		t.Fatalf("started time mismatch: got %v want %v", started, slotStart.UTC())
	}
	if !finished.Equal(slotStart.UTC().Add(15 * time.Minute)) {
		t.Fatalf("finished time mismatch: got %v want %v", finished, slotStart.UTC().Add(15*time.Minute))
	}
}

func TestMarketPricesE2E(t *testing.T) {
	source := newMarketSourceForE2E(t)
	_, info := getMarketInfoWithTokens(t, source)

	prices, err := source.GetPrices(info.UpTokenId)
	if err != nil {
		t.Fatalf("order book request failed: %v", err)
	}
	if prices == nil {
		t.Fatal("expected prices response")
	}

	for _, bid := range prices.SellOrders {
		if bid.Price < 0 || bid.Size < 0 {
			t.Fatalf("invalid bid price/size: price=%f size=%f", bid.Price, bid.Size)
		}
	}
	for _, ask := range prices.BuyOrders {
		if ask.Price < 0 || ask.Size < 0 {
			t.Fatalf("invalid ask price/size: price=%f size=%f", ask.Price, ask.Size)
		}
	}
}

func TestMarketResolvedE2E(t *testing.T) {
	source := newMarketSourceForE2E(t)
	_, info := getMarketInfoWithTokens(t, source)

	resolved, winner, err := source.Resolved(info.Id)
	if err != nil {
		t.Fatalf("resolution request failed: %v", err)
	}
	if resolved && winner > 1 {
		t.Fatalf("unexpected winner index: %d", winner)
	}
}
