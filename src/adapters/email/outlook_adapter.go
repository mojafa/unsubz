package email

import (
	"context"
	"fmt"

	"github.com/unsubz/unsubz/src/domain/models"
)

// OutlookAdapter implements EmailProvider for Outlook via Microsoft Graph.
type OutlookAdapter struct {
	store AccountStore
}

// NewOutlookAdapter creates a new OutlookAdapter.
func NewOutlookAdapter(store AccountStore) *OutlookAdapter {
	return &OutlookAdapter{store: store}
}

// ListMessages implements EmailProvider.
func (o *OutlookAdapter) ListMessages(ctx context.Context, accountID string, limit int) ([]*models.Message, error) {
	_ = ctx
	_ = accountID
	_ = limit
	return nil, fmt.Errorf("outlook: not implemented (use Microsoft Graph + device code flow)")
}

// GetMessage implements EmailProvider.
func (o *OutlookAdapter) GetMessage(ctx context.Context, accountID string, msgID string) (*models.Message, error) {
	_ = ctx
	_ = accountID
	_ = msgID
	return nil, fmt.Errorf("outlook: not implemented")
}

// SendMail implements EmailProvider.
func (o *OutlookAdapter) SendMail(ctx context.Context, accountID string, to, subject, body string) error {
	_ = ctx
	_ = accountID
	_ = to
	_ = subject
	_ = body
	return fmt.Errorf("outlook send: not implemented")
}
