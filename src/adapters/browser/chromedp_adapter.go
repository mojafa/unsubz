package browser

import (
	"context"
	"fmt"

	"github.com/unsubz/unsubz/src/domain/interactors"
)

// ChromedpAdapter implements BrowserAutomation using chromedp.
type ChromedpAdapter struct{}

// NewChromedpAdapter creates a new ChromedpAdapter.
func NewChromedpAdapter() *ChromedpAdapter {
	return &ChromedpAdapter{}
}

// Navigate implements BrowserAutomation.
func (c *ChromedpAdapter) Navigate(ctx context.Context, url string) error {
	_ = ctx
	_ = url
	return fmt.Errorf("chromedp: not implemented (add github.com/chromedp/chromedp)")
}

// Click implements BrowserAutomation.
func (c *ChromedpAdapter) Click(ctx context.Context, selector string) error {
	_ = ctx
	_ = selector
	return fmt.Errorf("chromedp: not implemented")
}

// Fill implements BrowserAutomation.
func (c *ChromedpAdapter) Fill(ctx context.Context, selector, value string) error {
	_ = ctx
	_ = selector
	_ = value
	return fmt.Errorf("chromedp: not implemented")
}

// Screenshot implements BrowserAutomation.
func (c *ChromedpAdapter) Screenshot(ctx context.Context) ([]byte, error) {
	_ = ctx
	return nil, fmt.Errorf("chromedp: not implemented")
}

// Close implements BrowserAutomation.
func (c *ChromedpAdapter) Close(ctx context.Context) error {
	_ = ctx
	return nil
}

// Ensure ChromedpAdapter implements BrowserAutomation.
var _ interactors.BrowserAutomation = (*ChromedpAdapter)(nil)
