package polymarket

import (
	"testing"
	"time"
)

func TestGetCurrentSlotStart(t *testing.T) {
	slotStart := getCurrentSlotStart()
	now := time.Now()

	if slotStart.After(now) {
		t.Fatalf("slot start should not be after now: %v > %v", slotStart, now)
	}
	if now.Sub(slotStart) >= 15*time.Minute {
		t.Fatalf("slot start should be within last 15 minutes: now=%v slotStart=%v", now, slotStart)
	}
	if slotStart.Minute()%15 != 0 || slotStart.Second() != 0 || slotStart.Nanosecond() != 0 {
		t.Fatalf("slot start should be aligned to 15-min boundary: %v", slotStart)
	}
}

func TestSlotStartNavigation(t *testing.T) {
	base := time.Date(2026, time.January, 17, 12, 30, 0, 0, time.UTC)
	next := getNextSlotStart(base)
	prev := getPrevSlotStart(base)

	if next != base.Add(15*time.Minute) {
		t.Fatalf("next slot mismatch: got %v want %v", next, base.Add(15*time.Minute))
	}
	if prev != base.Add(-15*time.Minute) {
		t.Fatalf("prev slot mismatch: got %v want %v", prev, base.Add(-15*time.Minute))
	}
}

func TestSlotIsActive(t *testing.T) {
	currentSlot := time.Now().Truncate(15 * time.Minute)
	if time.Now().Equal(currentSlot) {
		time.Sleep(1 * time.Second)
	}

	if !slotIsActive(currentSlot) {
		t.Fatalf("expected slot to be active")
	}

	inactiveStart := currentSlot.Add(-15 * time.Minute)
	if slotIsActive(inactiveStart) {
		t.Fatalf("expected slot to be inactive for older slot")
	}

	futureStart := currentSlot.Add(15 * time.Minute)
	if slotIsActive(futureStart) {
		t.Fatalf("expected slot to be inactive for future slot")
	}
}

func TestWaitUntilNextSlotPast(t *testing.T) {
	base := time.Now().Truncate(15 * time.Minute)
	slotStart := base.Add(-30 * time.Minute)
	start := time.Now()
	waitUntilNextSlot(slotStart)
	elapsed := time.Since(start)

	if elapsed > 50*time.Millisecond {
		t.Fatalf("expected immediate return, took %v", elapsed)
	}
}

func TestGetMarketSlug(t *testing.T) {
	slotStart := time.Unix(1700000000, 0).UTC()
	slug := getMarketSlug(slotStart)
	expected := "btc-updown-15m-1700000000"
	if slug != expected {
		t.Fatalf("slug mismatch: got %q want %q", slug, expected)
	}
}
