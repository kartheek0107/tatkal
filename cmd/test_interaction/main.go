package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/kartheek0107/tatkal-ultra/internal/browser"
	"github.com/kartheek0107/tatkal-ultra/internal/util"

	"github.com/chromedp/chromedp"
)

func main() {
	// 1. Get your optimized options (Headed for visual confirmation)
	opts := browser.GetOptimizedBrowserOptions(false)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// 2. Setup your Fetch Interceptor (Matching your engine.go)
	// We set debug=true to see the logs
	if err := browser.SetupFastBrowser(ctx, true); err != nil {
		log.Fatalf("Failed to init engine: %v", err)
	}

	util.InitRandom()

	fmt.Println("🚀 Starting Interaction Test...")
	start := time.Now()

	// 3. Navigate
	err := chromedp.Run(ctx,
		chromedp.Navigate(`https://www.irctc.co.in/nget/train-search`),
		chromedp.WaitVisible(`.search_btn.loginText`, chromedp.ByQuery),
	)
	if err != nil {
		log.Fatal(err)
	}

	// Print the blocked/allowed logs using your Flush function
	browser.FlushLogs()

	fmt.Printf("\n✅ Page Ready in %v. Moving mouse humanly...\n", time.Since(start))

	// 4. THE INTERACTION TEST
	// This uses your util.HumanClick (Bezier curves + Gaussian pauses)
	err = util.HumanClick(ctx, `.search_btn.loginText`)
	if err != nil {
		log.Fatal("HumanClick failed:", err)
	}

	fmt.Println("🖱️ Click dispatched! Waiting for Login Modal...")

	// Verify the Modal opened by looking for the UserID field
	err = chromedp.Run(ctx,
		chromedp.WaitVisible(`input[formcontrolname='userId']`, chromedp.ByQuery),
	)

	if err == nil {
		fmt.Println("💎 SUCCESS: Stealth interaction triggered the modal.")
	} else {
		fmt.Println("❌ Modal failed to appear. Possible Akamai block or layout change.")
	}

	fmt.Println("⏳ Test complete. Closing in 5 seconds...")
	time.Sleep(5 * time.Second)
}
