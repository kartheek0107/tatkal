package engine

import (
	"context"
	"log"

	"github.com/kartheek0107/tatkal-ultra/internal/util"
)

func StartBookingSequence(config BookingConfig) {
	log.Println("Syncing with NTP server...")
	util.SyncWithNTP()

	log.Println("Waiting for 11:00:00 AM...")
	util.WaitUntil(11, 0, 0)

	log.Println("GO TIME! Starting fast booking...")

	if err := ExecuteFastBook(context.Background(), config); err != nil {
		log.Fatalf("Booking failed: %v", err)
	}
}
