package engine

import (
	"log"

	"github.com/kartheek0107/tatkal-ultra/internal/util"
)

// StartBookingSequence runs the full production flow: NTP sync → wait → book.
func StartBookingSequence(cfg BookingConfig, headed bool) {
	log.Println("🕐 Syncing with NTP server...")
	util.SyncWithNTP()

	log.Println("⏳ Waiting for 11:00:00 AM (Tatkal AC) / 10:00:00 AM (Tatkal SL)...")
	targetHour := 10
	if cfg.Quota == "TATKAL" && (cfg.Class == "3A" || cfg.Class == "2A" || cfg.Class == "1A" || cfg.Class == "CC") {
		targetHour = 11
	}
	util.WaitUntil(targetHour, 0, 0)

	log.Println("🚀 GO TIME! Starting fast booking...")
	if err := ExecuteFastBook(nil, cfg, headed); err != nil {
		log.Fatalf("❌ Booking failed: %v", err)
	}
}

// RunInteractive executes booking immediately (no NTP wait). For testing.
func RunInteractive(cfg BookingConfig) {
	util.InitRandom()
	log.Println("🧪 Interactive mode — skipping NTP wait, running headed...")
	if err := ExecuteFastBook(nil, cfg, true); err != nil {
		log.Fatalf("❌ Booking failed: %v", err)
	}
}
