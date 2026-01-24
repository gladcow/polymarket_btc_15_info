package polymarket

import (
	"fmt"
	"time"

	"polymarket_btc_15_info/internal/logger"

	"go.uber.org/zap"
)

func getCurrentSlotStart() time.Time {
	return time.Now().Truncate(15 * time.Minute)
}

func getNextSlotStart(slotStart time.Time) time.Time {
	return slotStart.Add(15 * time.Minute)
}

func getPrevSlotStart(slotStart time.Time) time.Time {
	return slotStart.Add(-15 * time.Minute)
}

func slotIsActive(slotStart time.Time) bool {
	return time.Now().After(slotStart) && time.Now().Sub(slotStart) < 15*time.Minute
}

func waitUntilNextSlot(slotStart time.Time) {
	nextSlotStart := getNextSlotStart(slotStart)
	if time.Now().After(nextSlotStart) {
		logger.Log.Debug("next slot already started", zap.Time("slot_start", slotStart), zap.Time("next_slot_start", nextSlotStart))
		return
	}
	logger.Log.Info("waiting until next slot", zap.Time("slot_start", slotStart), zap.Time("next_slot_start", nextSlotStart))
	time.Sleep(nextSlotStart.Sub(time.Now()))
}

func getMarketSlug(slotStart time.Time) string {
	slug := fmt.Sprintf("btc-updown-15m-%d", slotStart.Unix())
	logger.Log.Debug("computed market slug", zap.Time("slot_start", slotStart), zap.String("slug", slug))
	return slug
}
