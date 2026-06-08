package browser

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

var setupOnce sync.Once

// SetupFastBrowser initializes ultra-fast request interception
func SetupFastBrowser(ctx context.Context, debug bool) error {
	var setupErr error

	setupOnce.Do(func() {
		// Setup listener FIRST
		chromedp.ListenTarget(ctx, func(ev interface{}) {
			if ev, ok := ev.(*fetch.EventRequestPaused); ok {
				handleRequestFast(ctx, ev, debug)
			}
		})
	})

	// Enable Network and Fetch domains
	setupErr = chromedp.Run(ctx,
		network.Enable(),
		fetch.Enable().WithPatterns([]*fetch.RequestPattern{
			{URLPattern: "*"}, // Intercept everything
		}),
	)

	return setupErr
}

// Global log buffer (only used when debug=true)
var logBuffer []string
var logMutex sync.Mutex

func handleRequestFast(ctx context.Context, ev *fetch.EventRequestPaused, debug bool) {
	// Use goroutine but with optimized execution
	go func() {
		url := ev.Request.URL
		urlLower := strings.ToLower(url)
		rt := ev.ResourceType

		// BLACKLIST: Block these domains entirely (optimized - most common first)
		shouldBlockDomain := strings.Contains(urlLower, "google") ||
			strings.Contains(urlLower, "askdisha") ||
			strings.Contains(urlLower, "corover") ||
			strings.Contains(urlLower, "adgebra") ||
			strings.Contains(urlLower, "techlab-cdn") ||
			strings.Contains(urlLower, "truenotify") ||
			strings.Contains(urlLower, "go-mpulse") ||
			strings.Contains(urlLower, "izooto") ||
			strings.Contains(urlLower, "clarity") ||
			strings.Contains(urlLower, "cloudflare") ||
			strings.Contains(urlLower, "disha-gcp")

		// WHITELIST: Allow structural resources (CSS/fonts for layout, scripts for function)
		isEssential := rt == network.ResourceTypeDocument ||
			rt == network.ResourceTypeScript ||
			rt == network.ResourceTypeStylesheet ||
			rt == network.ResourceTypeFont ||
			rt == network.ResourceTypeXHR ||
			rt == network.ResourceTypeFetch ||
			strings.Contains(urlLower, "captcha")

		// Buffered logging (non-blocking)
		if debug {
			var status string
			if shouldBlockDomain {
				status = "✗ DOMAIN"
			} else if isEssential {
				status = "✓ ALLOW"
			} else {
				status = "✗ BLOCK"
			}

			// Async log append (don't wait)
			go func() {
				logMutex.Lock()
				logBuffer = append(logBuffer, fmt.Sprintf("[%s] %s", status, url))
				logMutex.Unlock()
			}()
		}

		// Execute decision immediately
		if shouldBlockDomain || !isEssential {
			_ = chromedp.Run(ctx, fetch.FailRequest(ev.RequestID, network.ErrorReasonBlockedByClient))
		} else {
			_ = chromedp.Run(ctx, fetch.ContinueRequest(ev.RequestID))
		}
	}()
}

// FlushLogs prints all buffered logs (call after page load)
func FlushLogs() {
	logMutex.Lock()
	defer logMutex.Unlock()
	for _, log := range logBuffer {
		fmt.Println(log)
	}
	logBuffer = nil
}

// GetOptimizedBrowserOptions returns Chrome flags for maximum speed
func GetOptimizedBrowserOptions(headless bool) []chromedp.ExecAllocatorOption {
	return []chromedp.ExecAllocatorOption{
		// Anti-detection
		chromedp.Flag("disable-blink-features", "AutomationControlled"),

		// Disable heavy subsystems
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("disable-sync", true),
		chromedp.Flag("disable-background-networking", true),
		chromedp.Flag("disable-default-apps", true),
		chromedp.Flag("disable-hang-monitor", true),
		chromedp.Flag("disable-popup-blocking", true),
		chromedp.Flag("disable-prompt-on-repost", true),
		chromedp.Flag("disable-translate", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("no-default-browser-check", true),

		// Speed: network & rendering optimizations
		chromedp.Flag("dns-prefetch-disable", false),              // keep DNS prefetch ON
		chromedp.Flag("disable-background-timer-throttling", true), // don't throttle timers
		chromedp.Flag("disable-backgrounding-occluded-windows", true),
		chromedp.Flag("disable-renderer-backgrounding", true),
		chromedp.Flag("disable-ipc-flooding-protection", true),   // faster IPC
		chromedp.Flag("disable-client-side-phishing-detection", true),
		chromedp.Flag("disable-component-update", true),
		chromedp.Flag("metrics-recording-only", true),
		chromedp.Flag("safebrowsing-disable-auto-update", true),
		chromedp.Flag("process-per-site", true),                  // fewer renderer processes
		chromedp.Flag("enable-features", "NetworkService,NetworkServiceInProcess"), // in-process networking

		chromedp.Flag("headless", headless),
	}
}
