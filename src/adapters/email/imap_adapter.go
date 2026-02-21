package email

import (
	"context"
	"fmt"

	"github.com/unsubz/unsubz/src/domain/models"
)

// IMAPAdapter implements EmailProvider for generic IMAP servers.
type IMAPAdapter struct {
	store AccountStore
}

// NewIMAPAdapter creates a new IMAPAdapter.
func NewIMAPAdapter(store AccountStore) *IMAPAdapter {
	return &IMAPAdapter{store: store}
}

// ListMessages implements EmailProvider.
func (i *IMAPAdapter) ListMessages(ctx context.Context, accountID string, limit int) ([]*models.Message, error) {
	_ = ctx
	_ = accountID
	_ = limit
	return nil, fmt.Errorf("imap: not implemented (use go-imap)")
}

// GetMessage implements EmailProvider.
func (i *IMAPAdapter) GetMessage(ctx context.Context, accountID string, msgID string) (*models.Message, error) {
	_ = ctx
	_ = accountID
	_ = msgID
	return nil, fmt.Errorf("imap: not implemented")
}

// SendMail implements EmailProvider.
func (i *IMAPAdapter) SendMail(ctx context.Context, accountID string, to, subject, body string) error {
	_ = ctx
	_ = accountID
	_ = to
	_ = subject
	_ = body
	return fmt.Errorf("imap send: not implemented")
}
