package main

import (
	"flag"
	"log"

	"github.com/kartheek0107/tatkal-ultra/internal/engine"
	"github.com/kartheek0107/tatkal-ultra/internal/util"
)

func main() {
	configPath := flag.String("config", "configs/user.json", "Path to booking config JSON")
	testMode := flag.Bool("test", false, "Run immediately without NTP wait (interactive test)")
	headed := flag.Bool("headed", false, "Show browser window (non-headless)")
	flag.Parse()

	// Load config
	cfg, err := engine.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("❌ Config error: %v", err)
	}

	util.InitRandom()

	log.Printf("🎯 Booking: %s → %s on %s, Train %s (%s), Class %s\n",
		cfg.FromDisplay, cfg.ToDisplay, cfg.JourneyDate, cfg.TrainName, cfg.TrainNo, cfg.Class)

	if *testMode {
		// Interactive mode — run immediately with browser visible
		log.Println("🧪 Test mode — running immediately...")
		if err := engine.ExecuteFastBook(nil, cfg, true); err != nil {
			log.Fatalf("❌ Booking failed: %v", err)
		}
	} else {
		// Production mode — NTP sync → wait for tatkal time → go
		engine.StartBookingSequence(cfg, *headed)
	}
}
