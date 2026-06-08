package main

import (
	"flag"
	"log"

	"github.com/kartheek0107/tatkal-ultra/internal/engine"
	"github.com/kartheek0107/tatkal-ultra/internal/util"
)

func main() {
	configPath := flag.String("config", "configs/user.json", "Path to booking config JSON")
	flag.Parse()

	cfg, err := engine.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("❌ Config error: %v", err)
	}

	util.InitRandom()

	log.Printf("🧪 Interaction Test: %s → %s, Train %s (%s)\n",
		cfg.FromDisplay, cfg.ToDisplay, cfg.TrainName, cfg.TrainNo)

	// Run full booking flow interactively (headed, debug, no NTP wait)
	if err := engine.ExecuteFastBook(nil, cfg, true); err != nil {
		log.Fatalf("❌ Test failed: %v", err)
	}
}
