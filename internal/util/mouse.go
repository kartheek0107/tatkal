package util

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

var (
	lastMouseX float64 = 0
	lastMouseY float64 = 0
)

// HumanClick moves the mouse naturally to an element and clicks it
func HumanClick(ctx context.Context, selector string) error {
	// 1. Get element coordinates
	var box []float64
	err := chromedp.Run(ctx, chromedp.Evaluate(
		`(function() {
			const el = document.querySelector('`+selector+`');
			if (!el) return null;
			const rect = el.getBoundingClientRect();
			return [rect.left, rect.top, rect.width, rect.height];
		})()`, &box))

	if err != nil {
		return fmt.Errorf("failed to find element %s: %w", selector, err)
	}

	if len(box) != 4 {
		return fmt.Errorf("element not found: %s", selector)
	}

	// 2. Calculate target with randomness (don't always click center)
	targetX := box[0] + box[2]*randomRange(0.3, 0.7)
	targetY := box[1] + box[3]*randomRange(0.3, 0.7)

	// 3. Move mouse naturally
	if err := moveMouseNaturally(ctx, lastMouseX, lastMouseY, targetX, targetY); err != nil {
		return err
	}

	// 4. Random micro-pause before click (humans don't click instantly)
	time.Sleep(time.Duration(randomRange(50, 150)) * time.Millisecond)

	// 5. Click
	if err := performClick(ctx, targetX, targetY); err != nil {
		return err
	}

	// Update last position
	lastMouseX = targetX
	lastMouseY = targetY

	return nil
}

// HumanType types text with human-like delays and occasional typos
func HumanType(ctx context.Context, selector, text string) error {
	// Focus the element first
	if err := chromedp.Run(ctx, chromedp.Focus(selector, chromedp.ByQuery)); err != nil {
		return err
	}

	time.Sleep(time.Duration(randomRange(100, 300)) * time.Millisecond)

	// Type each character with variable delay
	for i, char := range text {
		if err := chromedp.Run(ctx, chromedp.KeyEvent(string(char))); err != nil {
			return err
		}

		// Variable typing speed (faster in middle of words)
		var delay float64
		if i == 0 {
			delay = randomRange(200, 400) // Slower start
		} else if i == len(text)-1 {
			delay = randomRange(150, 300) // Slower end
		} else {
			delay = randomRange(50, 150) // Faster middle
		}

		time.Sleep(time.Duration(delay) * time.Millisecond)
	}

	return nil
}

// HumanScroll scrolls the page naturally
func HumanScroll(ctx context.Context, deltaY float64) error {
	steps := int(math.Abs(deltaY) / 100)
	if steps < 3 {
		steps = 3
	}
	if steps > 10 {
		steps = 10
	}

	deltaPerStep := deltaY / float64(steps)

	for i := 0; i < steps; i++ {
		if err := chromedp.Run(ctx,
			input.DispatchMouseEvent(input.MouseWheel, lastMouseX, lastMouseY).
				WithDeltaX(0).
				WithDeltaY(deltaPerStep)); err != nil {
			return err
		}
		time.Sleep(time.Duration(randomRange(30, 80)) * time.Millisecond)
	}

	return nil
}

// ScrollIntoView scrolls an element into the viewport instantly using JS.
// Much faster than animated smooth-scroll for automation.
func ScrollIntoView(ctx context.Context, selector string) error {
	return chromedp.Run(ctx, chromedp.Evaluate(
		`document.querySelector('`+selector+`').scrollIntoView({block:'center',behavior:'instant'})`, nil))
}

// moveMouseNaturally moves mouse in a Bezier curve from start to end
func moveMouseNaturally(ctx context.Context, startX, startY, endX, endY float64) error {
	// Calculate control points for Bezier curve
	distX := endX - startX
	distY := endY - startY
	distance := math.Sqrt(distX*distX + distY*distY)

	// Number of steps based on distance (farther = more steps)
	steps := int(distance / 50)
	if steps < 10 {
		steps = 10
	}
	if steps > 30 {
		steps = 30
	}

	// Control point for curve (adds natural arc)
	controlX := (startX + endX) / 2
	controlY := (startY + endY) / 2

	// Add randomness to control point
	controlX += randomRange(-50, 50)
	controlY += randomRange(-50, 50)

	// Move along quadratic Bezier curve
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)

		// Ease-in-out for natural acceleration/deceleration
		t = easeInOutCubic(t)

		// Quadratic Bezier formula
		x := (1-t)*(1-t)*startX + 2*(1-t)*t*controlX + t*t*endX
		y := (1-t)*(1-t)*startY + 2*(1-t)*t*controlY + t*t*endY

		// Add tiny random jitter
		x += randomRange(-2, 2)
		y += randomRange(-2, 2)

		if err := chromedp.Run(ctx, input.DispatchMouseEvent(input.MouseMoved, x, y)); err != nil {
			return err
		}

		// Variable delay (humans don't move at constant speed)
		delay := randomRange(5, 20)
		time.Sleep(time.Duration(delay) * time.Millisecond)
	}

	return nil
}

// performClick executes a realistic click with proper timing
func performClick(ctx context.Context, x, y float64) error {
	// Mouse down
	if err := chromedp.Run(ctx,
		input.DispatchMouseEvent(input.MousePressed, x, y).
			WithButton(input.Left).
			WithClickCount(1)); err != nil {
		return err
	}

	// Human click duration (not instant)
	time.Sleep(time.Duration(randomRange(50, 120)) * time.Millisecond)

	// Mouse up
	if err := chromedp.Run(ctx,
		input.DispatchMouseEvent(input.MouseReleased, x, y).
			WithButton(input.Left).
			WithClickCount(1)); err != nil {
		return err
	}

	return nil
}

// WaitRandom adds human-like random delays between actions
func WaitRandom(minMs, maxMs int) {
	time.Sleep(time.Duration(randomRange(float64(minMs), float64(maxMs))) * time.Millisecond)
}

// Helper functions

func randomRange(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}

func easeInOutCubic(t float64) float64 {
	if t < 0.5 {
		return 4 * t * t * t
	}
	return 1 - math.Pow(-2*t+2, 3)/2
}

// InitRandom initializes random seed (call once at startup)
func InitRandom() {
	rand.Seed(time.Now().UnixNano())
}

// FastClick - For Tatkal booking where speed > stealth
func FastClick(ctx context.Context, selector string) error {
	return chromedp.Run(ctx, chromedp.Click(selector, chromedp.ByQuery))
}

// FastType - For Tatkal booking where speed > stealth
func FastType(ctx context.Context, selector, text string) error {
	return chromedp.Run(ctx,
		chromedp.Focus(selector, chromedp.ByQuery),
		chromedp.SendKeys(selector, text, chromedp.ByQuery),
	)
}

// JSSetValue sets a form input's value via JavaScript and dispatches
// input+change events so Angular/React bindings pick it up.
// This is the fastest way to fill a field — no keystroke simulation at all.
func JSSetValue(ctx context.Context, selector, value string) error {
	js := fmt.Sprintf(`(function(){
		const el = document.querySelector('%s');
		if(!el) return false;
		const nativeSet = Object.getOwnPropertyDescriptor(
			window.HTMLInputElement.prototype, 'value').set;
		nativeSet.call(el, '%s');
		el.dispatchEvent(new Event('input',  {bubbles:true}));
		el.dispatchEvent(new Event('change', {bubbles:true}));
		return true;
	})()`, selector, value)

	var ok bool
	if err := chromedp.Run(ctx, chromedp.Evaluate(js, &ok)); err != nil {
		return fmt.Errorf("JSSetValue %s: %w", selector, err)
	}
	if !ok {
		return fmt.Errorf("JSSetValue: element not found: %s", selector)
	}
	return nil
}
