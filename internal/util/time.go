package util

import (
	"log"
	"time"

	"github.com/beevik/ntp"
)

var timeOffset time.Duration

func SyncWithNTP() {
	response, err := ntp.Query("in.pool.ntp.org")
	if err != nil {
		log.Printf("Error querying NTP server: %v", err)
		timeOffset = 0
		return
	}
	timeOffset = response.ClockOffset
	log.Printf("NTP sync complete. Clock offset: %v", timeOffset)
}

func Now() time.Time {
	return time.Now().Add(timeOffset)
}

func WaitUntil(targetHour, targetMin, targetSec int) {
	for {
		now := Now()
		if now.Hour() == targetHour && now.Minute() == targetMin && now.Second() >= targetSec {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
}
