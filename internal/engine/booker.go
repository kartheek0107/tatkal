package engine

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/kartheek0107/tatkal-ultra/internal/browser"
	"github.com/kartheek0107/tatkal-ultra/internal/util"
)

// ExecuteFastBook is the entry point for the high-speed booking phase.
func ExecuteFastBook(ctx context.Context, cfg BookingConfig, headed bool) error {
	fmt.Printf("🎯 Starting booking for Train: %s (%s) at %v\n", cfg.TrainName, cfg.TrainNo, time.Now())

	// 1. Setup optimized browser
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		browser.GetOptimizedBrowserOptions(!headed)...,
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	browserCtx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// 2. Setup fast interception
	if err := browser.SetupFastBrowser(browserCtx, headed); err != nil {
		return fmt.Errorf("browser setup failed: %w", err)
	}

	time.Sleep(100 * time.Millisecond)
	log.Println("⚡ Fast browser ready. Navigating to IRCTC...")

	// 3. Navigate to IRCTC
	if err := chromedp.Run(browserCtx,
		chromedp.Navigate("https://www.irctc.co.in/nget/train-search"),
		chromedp.WaitReady("body"),
	); err != nil {
		return fmt.Errorf("navigation failed: %w", err)
	}

	if headed {
		browser.FlushLogs()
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
		{"Review & Captcha", performReviewAndCaptcha},
		{"Payment", performPayment},
	}

	for _, phase := range phases {
		log.Printf("📍 Phase: %s\n", phase.name)
		start := time.Now()
		if err := phase.fn(browserCtx, cfg); err != nil {
			if headed {
				log.Printf("❌ ERROR in phase %s: %v\n", phase.name, err)
				readInput("🛑 Booking paused due to error. Press ENTER to close browser and exit...")
			}
			return fmt.Errorf("%s failed: %w", phase.name, err)
		}
		log.Printf("✅ %s completed in %v\n", phase.name, time.Since(start))
	}

	log.Println("🎉 Booking flow completed!")
	return nil
}

// readInput reads a line from stdin (for OTP / captcha).
func readInput(prompt string) string {
	fmt.Print(prompt)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

// ──────────────────────────────────────────────
// Phase 2: Login (stealth + OTP)
// ──────────────────────────────────────────────

func performLogin(ctx context.Context, cfg BookingConfig) error {
	if err := chromedp.Run(ctx,
		chromedp.WaitVisible(`.search_btn.loginText`, chromedp.ByQuery),
	); err != nil {
		return fmt.Errorf("login button not visible: %w", err)
	}

	if err := util.FastClick(ctx, `.search_btn.loginText`); err != nil {
		return fmt.Errorf("click login: %w", err)
	}
	time.Sleep(1 * time.Second)

	// Fill credentials via JS — finds inputs by placeholder/formcontrolname
	log.Println("📝 Filling credentials...")
	loginFillJS := fmt.Sprintf(`(function(){
		var filled = 0;
		var inputs = document.querySelectorAll('input');
		for(var i=0; i<inputs.length; i++) {
			var inp = inputs[i];
			var ph = (inp.placeholder || '').toLowerCase();
			var fc = (inp.getAttribute('formcontrolname') || '').toLowerCase();
			var nativeSet = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype,'value').set;
			if(ph.includes('user') || fc.includes('userid')) {
				nativeSet.call(inp, '%s');
				inp.dispatchEvent(new Event('input',{bubbles:true}));
				filled++;
			}
			if(inp.type==='password' || ph.includes('password') || fc.includes('password')) {
				nativeSet.call(inp, '%s');
				inp.dispatchEvent(new Event('input',{bubbles:true}));
				filled++;
			}
		}
		return filled;
	})()`, cfg.Username, cfg.Password)
	var filled int
	_ = chromedp.Run(ctx, chromedp.Evaluate(loginFillJS, &filled))
	log.Printf("📝 Filled %d fields\n", filled)

	// Click OTP option text
	log.Println("🔐 Clicking OTP option...")
	otpJS := `(function(){
		var all = document.querySelectorAll('span, a, label, div, p');
		for(var i=0; i<all.length; i++) {
			var t = all[i].textContent.toLowerCase();
			if(t.includes('visually') || (t.includes('otp') && t.includes('captcha'))) {
				all[i].click(); return true;
			}
		}
		return false;
	})()`
	var otpOk bool
	_ = chromedp.Run(ctx, chromedp.Evaluate(otpJS, &otpOk))
	if otpOk {
		log.Println("✅ OTP option clicked")
	}

	// Click SIGN IN by text content
	signInJS := `(function(){
		var btns = document.querySelectorAll('button');
		for(var i=0; i<btns.length; i++) {
			var t = btns[i].textContent.trim().toUpperCase();
			if(t==='SIGN IN' || t==='LOGIN' || t==='SIGNIN') {
				btns[i].click(); return true;
			}
		}
		return false;
	})()`
	var signOk bool
	_ = chromedp.Run(ctx, chromedp.Evaluate(signInJS, &signOk))
	if signOk {
		log.Println("✅ SIGN IN clicked")
	} else {
		log.Println("⚠️  SIGN IN button not found by text")
	}

	log.Println("⏳ Waiting for login to complete...")
	time.Sleep(3 * time.Second)

	var loggedIn bool
	_ = chromedp.Run(ctx, chromedp.Evaluate(
		`document.querySelector('a.my-account, .welcome-user, .user-name-text') !== null`, &loggedIn))
	if loggedIn {
		log.Println("💎 Login successful!")
	} else {
		log.Println("⚠️  Login state unclear — continuing anyway...")
	}
	return nil
}

// ──────────────────────────────────────────────
// Phase 3: Train Search
// ──────────────────────────────────────────────

func performSearch(ctx context.Context, cfg BookingConfig) error {
	// Wait for autocomplete inputs (PrimeNG stable class)
	if err := chromedp.Run(ctx,
		chromedp.WaitVisible(`input.ui-autocomplete-input`, chromedp.ByQuery),
	); err != nil {
		return fmt.Errorf("search form not ready: %w", err)
	}

	// FROM station = 1st .ui-autocomplete-input
	log.Printf("📍 Setting FROM: %s (%s)\n", cfg.FromDisplay, cfg.FromStation)
	fromJS := fmt.Sprintf(`(function(){
		var inputs = document.querySelectorAll('input.ui-autocomplete-input');
		if(inputs.length < 1) return false;
		var inp = inputs[0];
		inp.click(); inp.focus();
		var ns = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype,'value').set;
		ns.call(inp, '%s');
		inp.dispatchEvent(new Event('input',{bubbles:true}));
		return true;
	})()`, cfg.FromStation)
	_ = chromedp.Run(ctx, chromedp.Evaluate(fromJS, nil))
	time.Sleep(1000 * time.Millisecond)

	// Pick from dropdown
	pickFromJS := fmt.Sprintf(`(function(){
		var items = document.querySelectorAll('li.ui-autocomplete-list-item');
		for(var i=0; i<items.length; i++) {
			if(items[i].textContent.toUpperCase().includes('%s')) { items[i].click(); return true; }
		}
		if(items.length>0) { items[0].click(); return true; }
		return false;
	})()`, strings.ToUpper(cfg.FromDisplay))
	_ = chromedp.Run(ctx, chromedp.Evaluate(pickFromJS, nil))
	time.Sleep(500 * time.Millisecond)

	// TO station = 2nd .ui-autocomplete-input
	log.Printf("📍 Setting TO: %s (%s)\n", cfg.ToDisplay, cfg.ToStation)
	toJS := fmt.Sprintf(`(function(){
		var inputs = document.querySelectorAll('input.ui-autocomplete-input');
		if(inputs.length < 2) return false;
		var inp = inputs[1];
		inp.click(); inp.focus();
		var ns = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype,'value').set;
		ns.call(inp, '%s');
		inp.dispatchEvent(new Event('input',{bubbles:true}));
		return true;
	})()`, cfg.ToStation)
	_ = chromedp.Run(ctx, chromedp.Evaluate(toJS, nil))
	time.Sleep(1000 * time.Millisecond)

	pickToJS := fmt.Sprintf(`(function(){
		var items = document.querySelectorAll('li.ui-autocomplete-list-item');
		for(var i=0; i<items.length; i++) {
			if(items[i].textContent.toUpperCase().includes('%s')) { items[i].click(); return true; }
		}
		if(items.length>0) { items[0].click(); return true; }
		return false;
	})()`, strings.ToUpper(cfg.ToDisplay))
	_ = chromedp.Run(ctx, chromedp.Evaluate(pickToJS, nil))
	time.Sleep(500 * time.Millisecond)

	// DATE — setting date using target calendar inputs and slash formatting
	formattedDate := strings.ReplaceAll(cfg.JourneyDate, "-", "/")
	log.Printf("📅 Setting date: %s (formatted: %s)\n", cfg.JourneyDate, formattedDate)
	dateJS := fmt.Sprintf(`(function(){
		var cal = document.querySelector('p-calendar input') || 
		          document.querySelector('[class*="ng-tns-c69-"] input');
		if (!cal) {
			var inputs = document.querySelectorAll('input');
			for(var i=0; i<inputs.length; i++) {
				var p = (inputs[i].placeholder || '');
				if(inputs[i].closest('p-calendar') || p.includes('/') || p.includes('Date') || p.includes('D.D.')) {
					cal = inputs[i];
					break;
				}
			}
		}
		if (!cal) return false;

		cal.click();
		cal.focus();
		var ns = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype,'value').set;
		ns.call(cal, '%s');
		cal.dispatchEvent(new Event('input',{bubbles:true}));
		cal.dispatchEvent(new Event('change',{bubbles:true}));
		return true;
	})()`, formattedDate)
	var dateOk bool
	_ = chromedp.Run(ctx, chromedp.Evaluate(dateJS, &dateOk))
	if dateOk {
		log.Println("✅ Date set successfully")
	} else {
		log.Println("⚠️  Failed to set date")
	}
	time.Sleep(300 * time.Millisecond)
	_ = chromedp.Run(ctx, chromedp.Evaluate(`document.body.click()`, nil))
	time.Sleep(300 * time.Millisecond)

	// QUOTA
	if cfg.Quota != "" && cfg.Quota != "GENERAL" {
		log.Printf("🎫 Setting quota: %s\n", cfg.Quota)
		_ = chromedp.Run(ctx, chromedp.Click(`p-dropdown[formcontrolname='journeyQuota']`, chromedp.ByQuery))
		time.Sleep(300 * time.Millisecond)
		quotaJS := fmt.Sprintf(`(function(){
			var li = document.querySelector('li[aria-label="%s"]');
			if(li) { li.click(); return true; } return false;
		})()`, cfg.Quota)
		_ = chromedp.Run(ctx, chromedp.Evaluate(quotaJS, nil))
	}

	// SUBMIT
	log.Println("🔍 Submitting search...")
	searchJS := `(function(){
		var btns = document.querySelectorAll('button');
		for(var i=0; i<btns.length; i++) {
			var t = btns[i].textContent.trim().toUpperCase();
			if(t.includes('SEARCH') || t.includes('FIND')) { btns[i].click(); return true; }
		}
		var sb = document.querySelector('button.search_btn');
		if(sb) { sb.click(); return true; }
		return false;
	})()`
	_ = chromedp.Run(ctx, chromedp.Evaluate(searchJS, nil))

	if err := chromedp.Run(ctx,
		chromedp.WaitVisible(`app-train-list`, chromedp.ByQuery),
	); err != nil {
		return fmt.Errorf("train list not loaded: %w", err)
	}

	log.Println("✅ Search results loaded")
	return nil
}

// ──────────────────────────────────────────────
// Phase 4: Train Selection
// ──────────────────────────────────────────────

func performTrainSelection(ctx context.Context, cfg BookingConfig) error {
	// Locate the target train card by train number
	log.Printf("🚆 Looking for train: %s (%s)\n", cfg.TrainName, cfg.TrainNo)

	trainJS := fmt.Sprintf(`(function(){
		const blocks = document.querySelectorAll('app-train-avl-enq');
		for(const b of blocks) {
			if(b.textContent.includes('%s')) {
				b.scrollIntoView({block:'center',behavior:'instant'});
				return true;
			}
		}
		return false;
	})()`, cfg.TrainNo)

	var found bool
	if err := chromedp.Run(ctx, chromedp.Evaluate(trainJS, &found)); err != nil {
		return fmt.Errorf("locate train: %w", err)
	}
	if !found {
		return fmt.Errorf("train %s not found in results", cfg.TrainNo)
	}
	time.Sleep(300 * time.Millisecond)

	// Click the class tab (SL, 3A, 2A, etc.)
	log.Printf("💺 Selecting class: %s\n", cfg.Class)
	classMap := map[string]string{
		"SL": "Sleeper (SL)", "3A": "Third AC (3A)", "2A": "Second AC (2A)",
		"1A": "First AC (1A)", "CC": "AC Chair Car (CC)", "3E": "Third AC Economy (3E)",
	}
	classLabel := classMap[cfg.Class]
	if classLabel == "" {
		classLabel = cfg.Class
	}

	classJS := fmt.Sprintf(`(function(){
		const divs = document.querySelectorAll('div.pre-avl');
		for(const d of divs) {
			const block = d.closest('app-train-avl-enq');
			if(block && block.textContent.includes('%s') && d.textContent.includes('%s')) {
				d.click();
				return true;
			}
		}
		return false;
	})()`, cfg.TrainNo, classLabel)

	var classFound bool
	if err := chromedp.Run(ctx, chromedp.Evaluate(classJS, &classFound)); err != nil {
		return fmt.Errorf("click class: %w", err)
	}
	if !classFound {
		return fmt.Errorf("class %s not found for train %s", cfg.Class, cfg.TrainNo)
	}
	time.Sleep(500 * time.Millisecond)

	// Wait for availability row to load, then click the date card
	log.Println("📅 Selecting availability date...")
	time.Sleep(500 * time.Millisecond) // let availability row render

	// Convert date from DD-MM-YYYY to "DD Mon" for matching DOM text (e.g. "12 Jun")
	months := map[string]string{
		"01": "Jan", "02": "Feb", "03": "Mar", "04": "Apr",
		"05": "May", "06": "Jun", "07": "Jul", "08": "Aug",
		"09": "Sep", "10": "Oct", "11": "Nov", "12": "Dec",
	}
	dateParts := strings.Split(cfg.JourneyDate, "-")
	dateMatch := ""
	if len(dateParts) == 3 {
		dateMatch = dateParts[0] + " " + months[dateParts[1]] // e.g. "12 Jun"
	}
	log.Printf("📅 Looking for date slot matching: %s\n", dateMatch)

	dateJS := fmt.Sprintf(`(function(){
		// Find the correct train block
		var block = null;
		var blocks = document.querySelectorAll('app-train-avl-enq');
		for(var i=0; i<blocks.length; i++) {
			if(blocks[i].textContent.includes('%s')) { block = blocks[i]; break; }
		}
		if(!block) return 'no-block';

		// td.link = date availability cells (NOT class label cells)
		var slots = block.querySelectorAll('td.link');
		if(slots.length === 0) return 'no-slots-found(tds=' + block.querySelectorAll('td').length + ')';

		// Try to match the specific journey date
		for(var i=0; i<slots.length; i++) {
			if(slots[i].textContent.includes('%s')) {
				slots[i].click();
				return 'matched:' + slots[i].textContent.trim().substring(0,30);
			}
		}
		// Fallback: click the first date slot
		slots[0].click();
		return 'fallback:' + slots[0].textContent.trim().substring(0,30);
	})()`, cfg.TrainNo, dateMatch)

	var dateResult string
	if err := chromedp.Run(ctx, chromedp.Evaluate(dateJS, &dateResult)); err != nil {
		return fmt.Errorf("select date availability: %w", err)
	}
	log.Printf("📅 Date selection result: %s\n", dateResult)
	time.Sleep(500 * time.Millisecond)

	// Click "Book Now" (with polling loop for Tatkal timing / countdown)
	log.Println("🎫 Clicking Book Now (polling)...")
	var booked bool
	for i := 0; i < 150; i++ { // Poll for up to 15 seconds (150 * 100ms)
		bookJS := fmt.Sprintf(`(function(){
			const btns = document.querySelectorAll('button');
			for(const b of btns) {
				const block = b.closest('app-train-avl-enq');
				if(block && block.textContent.includes('%s') && b.textContent.includes('Book Now')) {
					b.click();
					return true;
				}
			}
			return false;
		})()`, cfg.TrainNo)

		_ = chromedp.Run(ctx, chromedp.Evaluate(bookJS, &booked))
		if booked {
			log.Println("✅ Book Now clicked successfully!")
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	if !booked {
		return fmt.Errorf("Book Now button not found for train %s after 15 seconds", cfg.TrainNo)
	}

	// Handle date variance confirmation dialog ("Yes" button)
	log.Println("📋 Checking for date variance dialog (non-blocking)...")
	dialogCtx, dialogCancel := context.WithTimeout(ctx, 1*time.Second)
	_ = chromedp.Run(dialogCtx, chromedp.WaitVisible(`span.ui-button-text`, chromedp.ByQuery))
	dialogCancel()

	yesJS := `(function(){
		const spans = document.querySelectorAll('span.ui-button-text');
		for(const s of spans) {
			if(s.textContent.trim() === 'Yes') { s.closest('button').click(); return true; }
		}
		return false;
	})()`
	var clickedYes bool
	_ = chromedp.Run(ctx, chromedp.Evaluate(yesJS, &clickedYes))
	if clickedYes {
		log.Println("✅ Clicked 'Yes' on date variance dialog")
		time.Sleep(500 * time.Millisecond)
	}

	log.Println("✅ Train selected and booking initiated")
	return nil
}

// ──────────────────────────────────────────────
// Phase 5: Passenger Details
// ──────────────────────────────────────────────

func performPassengerFill(ctx context.Context, cfg BookingConfig) error {
	// Wait for passenger input page
	if err := chromedp.Run(ctx,
		chromedp.WaitVisible(`app-passenger-input`, chromedp.ByQuery),
	); err != nil {
		return fmt.Errorf("passenger page not loaded: %w", err)
	}
	time.Sleep(500 * time.Millisecond)

	if cfg.AutoSelectPassengers {
		// Try auto-select from saved passengers popup
		log.Println("👤 Attempting to auto-select saved passengers...")
		autoJS := `(function(){
			const btn = document.querySelector('.prengerList, .savedPsngrBtn, [class*="saved"]');
			if(btn) { btn.click(); return true; }
			return false;
		})()`
		var hasPopup bool
		_ = chromedp.Run(ctx, chromedp.Evaluate(autoJS, &hasPopup))

		if hasPopup {
			time.Sleep(800 * time.Millisecond)
			// Select each passenger by name
			for _, p := range cfg.Passengers {
				selectJS := fmt.Sprintf(`(function(){
					const labels = document.querySelectorAll('label');
					for(const l of labels) {
						if(l.textContent.includes('%s')) {
							const cb = l.querySelector('input[type="checkbox"]') || l.previousElementSibling;
							if(cb && !cb.checked) cb.click();
							return true;
						}
					}
					return false;
				})()`, p.Name)
				_ = chromedp.Run(ctx, chromedp.Evaluate(selectJS, nil))
				time.Sleep(200 * time.Millisecond)
			}

			// Confirm selection
			doneJS := `(function(){
				const btns = document.querySelectorAll('button');
				for(const b of btns) {
					if(b.textContent.includes('Done') || b.textContent.includes('Add')) {
						b.click(); return true;
					}
				}
				return false;
			})()`
			_ = chromedp.Run(ctx, chromedp.Evaluate(doneJS, nil))
			time.Sleep(500 * time.Millisecond)
		}
	}

	// Verify or manually fill passengers
	for i, p := range cfg.Passengers {
		log.Printf("👤 Verifying passenger %d: %s\n", i+1, p.Name)
		nameSelector := fmt.Sprintf(`input[placeholder='Passenger Name %d'], input[formcontrolname='passengerName']:nth-of-type(%d)`, i+1, i+1)
		var nameVal string
		_ = chromedp.Run(ctx, chromedp.Value(nameSelector, &nameVal, chromedp.ByQuery))

		if nameVal == "" {
			// Manual fill
			log.Printf("  ✏️ Manually filling passenger %d...\n", i+1)
			_ = util.FastType(ctx, nameSelector, p.Name)
			time.Sleep(200 * time.Millisecond)
		}
	}

	// Scroll down to payment preferences
	log.Println("📜 Scrolling to payment preferences...")
	_ = util.HumanScroll(ctx, 800)
	time.Sleep(300 * time.Millisecond)

	// Select payment method
	log.Printf("💳 Selecting payment: %s\n", cfg.PaymentMethod)
	paymentLabel := "Pay through BHIM/UPI"
	switch cfg.PaymentMethod {
	case "DEBIT":
		paymentLabel = "Pay through Debit Card"
	case "CREDIT":
		paymentLabel = "Pay through Credit Card"
	}

	payJS := fmt.Sprintf(`(function(){
		const labels = document.querySelectorAll('label');
		for(const l of labels) {
			if(l.textContent.includes('%s')) {
				const radio = l.querySelector('input[type="radio"]') || l.previousElementSibling;
				if(radio) radio.click();
				return true;
			}
		}
		return false;
	})()`, paymentLabel)
	_ = chromedp.Run(ctx, chromedp.Evaluate(payJS, nil))
	time.Sleep(300 * time.Millisecond)

	// Click Continue
	log.Println("➡️ Clicking Continue...")
	continueJS := `(function(){
		const btns = document.querySelectorAll('button');
		for(const b of btns) {
			if(b.textContent.trim() === 'Continue') { b.click(); return true; }
		}
		return false;
	})()`
	var continued bool
	if err := chromedp.Run(ctx, chromedp.Evaluate(continueJS, &continued)); err != nil {
		return fmt.Errorf("click continue: %w", err)
	}
	if !continued {
		return fmt.Errorf("Continue button not found")
	}

	// Wait for transition
	time.Sleep(2 * time.Second)

	log.Println("✅ Passenger details submitted")
	return nil
}

// ──────────────────────────────────────────────
// Phase 6: Review & Captcha
// ──────────────────────────────────────────────

func performReviewAndCaptcha(ctx context.Context, cfg BookingConfig) error {
	// Wait for review page
	log.Println("📋 Waiting for review page...")
	time.Sleep(2 * time.Second)

	// Look for captcha image
	if err := chromedp.Run(ctx,
		chromedp.WaitVisible(`img.captcha-img, img[alt*='captcha'], img[class*='captcha']`, chromedp.ByQuery),
	); err != nil {
		log.Println("⚠️  Captcha image not found, attempting to continue anyway...")
	}

	// Prompt for captcha
	captcha := readInput("🔐 Enter CAPTCHA shown in browser: ")
	if captcha == "" {
		return fmt.Errorf("empty captcha provided")
	}

	// Enter captcha
	captchaSelectors := []string{
		`input[placeholder='Enter Captcha']`,
		`input[id='captcha']`,
		`input[formcontrolname='captchaInputField']`,
		`input[name='captchaInput']`,
	}
	var typed bool
	for _, sel := range captchaSelectors {
		if err := util.FastType(ctx, sel, captcha); err == nil {
			typed = true
			break
		}
	}
	if !typed {
		return fmt.Errorf("could not find captcha input field")
	}
	time.Sleep(300 * time.Millisecond)

	// Click Continue / Submit
	continueJS := `(function(){
		const btns = document.querySelectorAll('button');
		for(const b of btns) {
			const t = b.textContent.trim().toLowerCase();
			if(t === 'continue' || t === 'submit') { b.click(); return true; }
		}
		return false;
	})()`
	if err := chromedp.Run(ctx, chromedp.Evaluate(continueJS, nil)); err != nil {
		return fmt.Errorf("click submit captcha: %w", err)
	}

	time.Sleep(2 * time.Second)
	log.Println("✅ Review submitted")

	// --- OTP Handling (comes after review, before payment) ---
	log.Println("📱 Checking for OTP prompt...")
	time.Sleep(2 * time.Second)

	// Check if OTP field appeared
	otpCheckJS := `document.querySelector('input[placeholder*="OTP"], input[formcontrolname*="otp"], input[id*="otp"]') !== null`
	var hasOTP bool
	_ = chromedp.Run(ctx, chromedp.Evaluate(otpCheckJS, &hasOTP))

	if hasOTP {
		log.Println("🔑 OTP field detected! Waiting for your input...")
		otp := readInput("🔑 Enter OTP received on mobile: ")
		if otp == "" {
			return fmt.Errorf("empty OTP provided")
		}

		// Inject OTP
		otpSelectors := []string{
			`input[placeholder*='OTP']`,
			`input[formcontrolname*='otp']`,
			`input[id*='otp']`,
		}
		for _, sel := range otpSelectors {
			if err := util.FastType(ctx, sel, otp); err == nil {
				break
			}
		}
		time.Sleep(200 * time.Millisecond)

		// Submit OTP
		submitJS := `(function(){
			const btns = document.querySelectorAll('button');
			for(const b of btns) {
				const t = b.textContent.trim().toLowerCase();
				if(t.includes('submit') || t.includes('verify') || t.includes('continue')) {
					b.click(); return true;
				}
			}
			return false;
		})()`
		_ = chromedp.Run(ctx, chromedp.Evaluate(submitJS, nil))
		time.Sleep(3 * time.Second)
		log.Println("✅ OTP submitted")
	} else {
		log.Println("ℹ️  No OTP prompt detected — proceeding to payment...")
	}

	return nil
}

// ──────────────────────────────────────────────
// Phase 7: Payment
// ──────────────────────────────────────────────

func performPayment(ctx context.Context, cfg BookingConfig) error {
	// Wait for payment page
	log.Println("💰 Waiting for payment page...")
	time.Sleep(3 * time.Second)

	// Verify we're on the payment page
	var href string
	_ = chromedp.Run(ctx, chromedp.Evaluate(`window.location.href`, &href))
	log.Printf("📍 Current URL: %s\n", href)

	// Look for IRCTC iPay option (usually pre-selected)
	log.Println("💳 Verifying payment method selection...")
	payVerifyJS := `(function(){
		const items = document.querySelectorAll('li, div.payment-option, .bank-option');
		for(const item of items) {
			if(item.textContent.includes('IRCTC iPay') || item.textContent.includes('UPI')) {
				item.click();
				return true;
			}
		}
		return false;
	})()`
	_ = chromedp.Run(ctx, chromedp.Evaluate(payVerifyJS, nil))
	time.Sleep(500 * time.Millisecond)

	// Locate "Pay & Book" button
	log.Println("🔒 Looking for Pay & Book button...")
	payBtnJS := `(function(){
		const btns = document.querySelectorAll('button');
		for(const b of btns) {
			if(b.textContent.includes('Pay') && b.textContent.includes('Book')) {
				return true;
			}
		}
		return false;
	})()`
	var payReady bool
	_ = chromedp.Run(ctx, chromedp.Evaluate(payBtnJS, &payReady))

	if payReady {
		log.Println("✅ Pay & Book button found!")
		log.Println("⚠️  STOPPED before final payment. Review the booking in the browser.")
		confirm := readInput("Type 'PAY' to confirm payment, or anything else to abort: ")
		if confirm == "PAY" {
			clickPayJS := `(function(){
				const btns = document.querySelectorAll('button');
				for(const b of btns) {
					if(b.textContent.includes('Pay') && b.textContent.includes('Book')) {
						b.click(); return true;
					}
				}
				return false;
			})()`
			_ = chromedp.Run(ctx, chromedp.Evaluate(clickPayJS, nil))
			log.Println("💸 Payment initiated! Complete in the payment gateway...")
			// Keep browser alive for payment gateway
			time.Sleep(120 * time.Second)
		} else {
			log.Println("❌ Payment aborted by user.")
		}
	} else {
		log.Println("⚠️  Pay & Book button not found. Check the browser manually.")
		time.Sleep(60 * time.Second)
	}

	return nil
}
