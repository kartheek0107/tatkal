package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/kartheek0107/tatkal-ultra/internal/browser"
)

func main() {
	fmt.Println("🚀 Starting Fast Browser Test...")

	// 1. Setup optimized browser context
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		browser.GetOptimizedBrowserOptions(false)..., // false = visible browser
	)

	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer allocCancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// Add generous timeout
	ctx, timeoutCancel := context.WithTimeout(ctx, 60*time.Second)
	defer timeoutCancel()

	// 2. Setup fast browser with debug mode
	fmt.Println("⚙️  Setting up request interception...")
	if err := browser.SetupFastBrowser(ctx, true); err != nil {
		log.Fatal("❌ Failed to setup fast browser:", err)
	}

	// Small delay to ensure listener is ready
	time.Sleep(100 * time.Millisecond)

	fmt.Println("🌐 Navigating to IRCTC...")
	start := time.Now()

	// 3. Navigate to IRCTC
	err := chromedp.Run(ctx,
		chromedp.Navigate("https://www.irctc.co.in/nget/train-search"),
		chromedp.WaitReady("body", chromedp.ByQuery),
	)

	if err != nil {
		log.Fatal("❌ Navigation failed:", err)
	}

	elapsed := time.Since(start)

	// Flush logs AFTER page loads (doesn't affect timing)
	fmt.Println("\n📝 Request Log:")
	browser.FlushLogs()

	fmt.Printf("\n" + strings.Repeat("=", 50) + "\n")
	fmt.Printf("✅ SUCCESS!\n")
	fmt.Printf("📊 Page loaded in: %v\n", elapsed)
	fmt.Printf("👀 Check browser - should show unstyled IRCTC page\n")
	fmt.Printf(strings.Repeat("=", 50) + "\n\n")

	// Try to find login button
	var loginVisible bool
	err = chromedp.Run(ctx,
		chromedp.Evaluate(`document.querySelector('.search_btn.loginText') !== null`, &loginVisible),
	)

	if err == nil && loginVisible {
		fmt.Println("✅ Login button found!")
	} else {
		fmt.Println("⚠️  Login button not found, but page loaded")
	}

	// Keep browser open for inspection
	fmt.Println("\n⏳ Keeping browser open for 20 seconds...")
	time.Sleep(20 * time.Second)
}
