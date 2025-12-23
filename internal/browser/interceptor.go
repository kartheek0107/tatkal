package browser

import (
	"context"
	"strings"

	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

// SetupInterceptor configures the browser to only load essential assets.
func SetupInterceptor(ctx context.Context) error {
	// Enable both Network and Fetch domains
	chromedp.ListenTarget(ctx, func(ev interface{}) {
		if ev, ok := ev.(*fetch.EventRequestPaused); ok {
			go handleInterceptedRequest(ctx, ev)
		}
	})

	return chromedp.Run(ctx,
		network.Enable(),
		fetch.Enable().WithPatterns([]*fetch.RequestPattern{
			{URLPattern: "*", ResourceType: network.ResourceTypeImage},
			{URLPattern: "*", ResourceType: network.ResourceTypeStylesheet},
			{URLPattern: "*", ResourceType: network.ResourceTypeFont},
			{URLPattern: "*", ResourceType: network.ResourceTypeMedia},
		}),
	)
}

func handleInterceptedRequest(ctx context.Context, ev *fetch.EventRequestPaused) {
	// Safeguard against context cancellation
	if ctx.Err() != nil {
		return
	}

	req := ev.Request
	shouldAllow := false

	// Allow CAPTCHA images
	if ev.ResourceType == network.ResourceTypeImage &&
		strings.Contains(strings.ToLower(req.URL), "captcha") {
		shouldAllow = true
	}

	var err error
	if shouldAllow {
		err = fetch.ContinueRequest(ev.RequestID).Do(ctx)
	} else {
		err = fetch.FailRequest(ev.RequestID, network.ErrorReasonBlockedByClient).Do(ctx)
	}

	if err != nil && ctx.Err() == nil {
		// Log error if context is still valid
		_ = err // Handle appropriately
	}
}
