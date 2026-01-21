package polymarket

import (
	"fmt"
	"time"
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
		return
	}
	time.Sleep(nextSlotStart.Sub(time.Now()))
}

func getMarketSlug(slotStart time.Time) string {
	return fmt.Sprintf("btc-updown-15m-%d", slotStart.Unix())
}
