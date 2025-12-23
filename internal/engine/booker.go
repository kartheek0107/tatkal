package engine

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/kartheek0107/tatkal-ultra/internal/browser"
)

// ExecuteFastBook is the entry point for the high-speed booking phase.
func ExecuteFastBook(ctx context.Context, cfg BookingConfig) error {
	fmt.Printf("🎯 Starting booking for Train: %s at %v\n", cfg.TrainNo, time.Now())

	// 1. Setup optimized browser (headless for production)
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		browser.GetOptimizedBrowserOptions(true)..., // true = headless
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	browserCtx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// 2. Setup fast interception (no debug in production)
	if err := browser.SetupFastBrowser(browserCtx, false); err != nil {
		return fmt.Errorf("browser setup failed: %w", err)
	}

	// Small delay for listener
	time.Sleep(100 * time.Millisecond)

	log.Println("⚡ Fast browser ready. Navigating to IRCTC...")

	// 3. Navigate to IRCTC
	if err := chromedp.Run(browserCtx,
		chromedp.Navigate("https://www.irctc.co.in/nget/train-search"),
		chromedp.WaitReady("body"),
	); err != nil {
		return fmt.Errorf("navigation failed: %w", err)
	}

	log.Println("✅ IRCTC loaded. Beginning booking sequence...")

	// Execute booking phases
	phases := []struct {
		name string
		fn   func(context.Context, BookingConfig) error
	}{
		{"Login", performLogin},
		{"Search", performSearch},
		{"Select Train", performTrainSelection},
		{"Fill Passengers", performPassengerFill},
		{"Captcha & Submit", performFinalSubmit},
	}

	for _, phase := range phases {
		log.Printf("📍 Phase: %s\n", phase.name)
		if err := phase.fn(browserCtx, cfg); err != nil {
			return fmt.Errorf("%s failed: %w", phase.name, err)
		}
	}

	log.Println("🎉 Booking completed successfully!")
	return nil
}

// Placeholder functions - implement these based on IRCTC selectors
func performLogin(ctx context.Context, cfg BookingConfig) error {
	return chromedp.Run(ctx,
		chromedp.WaitVisible(".search_btn.loginText", chromedp.ByQuery),
		chromedp.Click(".search_btn.loginText", chromedp.ByQuery),
		chromedp.WaitVisible("input[formcontrolname='userid']", chromedp.ByQuery),
		chromedp.SendKeys("input[formcontrolname='userid']", cfg.Username),
		chromedp.SendKeys("input[formcontrolname='password']", cfg.Password),
		// Add captcha solving here
		chromedp.Click("button[type='submit']", chromedp.ByQuery),
	)
}

func performSearch(ctx context.Context, cfg BookingConfig) error {
	// TODO: Implement search logic with from/to/date
	return nil
}

func performTrainSelection(ctx context.Context, cfg BookingConfig) error {
	// TODO: Select train and class
	return nil
}

func performPassengerFill(ctx context.Context, cfg BookingConfig) error {
	// TODO: Fill passenger details
	return nil
}

func performFinalSubmit(ctx context.Context, cfg BookingConfig) error {
	// TODO: Final captcha and payment
	return nil
}
