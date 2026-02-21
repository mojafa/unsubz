package executor

import (
	"bytes"
	"context"
	"fmt"
	"net/http"

	"github.com/unsubz/unsubz/src/domain/interactors"
	"github.com/unsubz/unsubz/src/domain/models"
)

// RFC 8058: mail receiver sends the List-Unsubscribe-Post key/value as the request body.
const oneClickBody = "List-Unsubscribe=One-Click"

// OneClickPost executes one-click unsubscribe per RFC 8058.
type OneClickPost struct {
	client *http.Client
}

// NewOneClickPost creates a new OneClickPost executor.
func NewOneClickPost(client *http.Client) *OneClickPost {
	if client == nil {
		client = http.DefaultClient
	}
	return &OneClickPost{client: client}
}

// CanHandle implements UnsubscribeExecutor.
func (o *OneClickPost) CanHandle(lu *models.ListUnsubscribe) bool {
	return lu != nil && lu.OneClick && lu.OneClickURL != ""
}

// Execute implements UnsubscribeExecutor.
func (o *OneClickPost) Execute(ctx context.Context, lu *models.ListUnsubscribe, msg *models.Message) error {
	_ = msg
	body := bytes.NewReader([]byte(oneClickBody))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, lu.OneClickURL, body)
	if err != nil {
		return fmt.Errorf("oneclick post: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "unsubz/1.0")

	resp, err := o.client.Do(req)
	if err != nil {
		return fmt.Errorf("oneclick post: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("oneclick post: status %d", resp.StatusCode)
	}
	return nil
}

// Ensure OneClickPost implements UnsubscribeExecutor.
var _ interactors.UnsubscribeExecutor = (*OneClickPost)(nil)
