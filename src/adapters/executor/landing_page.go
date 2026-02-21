package executor

import (
	"context"
	"fmt"

	"github.com/unsubz/unsubz/src/domain/interactors"
	"github.com/unsubz/unsubz/src/domain/models"
)

// LandingPageExecutor uses a headless browser to complete unsubscribe on a webpage.
type LandingPageExecutor struct {
	browser interactors.BrowserAutomation
}

// NewLandingPageExecutor creates a new LandingPageExecutor.
func NewLandingPageExecutor(browser interactors.BrowserAutomation) *LandingPageExecutor {
	return &LandingPageExecutor{browser: browser}
}

// CanHandle implements UnsubscribeExecutor.
func (l *LandingPageExecutor) CanHandle(lu *models.ListUnsubscribe) bool {
	return lu != nil && len(lu.URLs) > 0
}

// Execute implements UnsubscribeExecutor.
func (l *LandingPageExecutor) Execute(ctx context.Context, lu *models.ListUnsubscribe, msg *models.Message) error {
	_ = msg
	url := lu.OneClickURL
	if url == "" && len(lu.URLs) > 0 {
		url = lu.URLs[0]
	}
	if url == "" {
		return fmt.Errorf("landing page: no URL")
	}

	if err := l.browser.Navigate(ctx, url); err != nil {
		return fmt.Errorf("landing page navigate: %w", err)
	}

	// Common unsubscribe button patterns - try in order
	selectors := []string{
		"a[href*='unsubscribe']",
		"button:contains('Unsubscribe')",
		"[data-action='unsubscribe']",
		"input[value='Unsubscribe']",
		".unsubscribe",
	}

	for _, sel := range selectors {
		err := l.browser.Click(ctx, sel)
		if err == nil {
			return nil
		}
		// Continue to next selector
	}

	return fmt.Errorf("landing page: could not find unsubscribe control (manual mode needed)")
}

// Ensure LandingPageExecutor implements UnsubscribeExecutor.
var _ interactors.UnsubscribeExecutor = (*LandingPageExecutor)(nil)
