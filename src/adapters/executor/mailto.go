package executor

import (
	"context"
	"fmt"
	"net/url"

	"github.com/unsubz/unsubz/src/domain/interactors"
	"github.com/unsubz/unsubz/src/domain/models"
)

// MailtoExecutor sends unsubscribe via mailto (uses EmailProvider.SendMail).
type MailtoExecutor struct {
	sender MailSender
}

// MailSender sends an email (e.g. via Gmail/Outlook API).
type MailSender interface {
	SendMail(ctx context.Context, accountID string, to, subject, body string) error
}

// NewMailtoExecutor creates a new MailtoExecutor.
func NewMailtoExecutor(sender MailSender) *MailtoExecutor {
	return &MailtoExecutor{sender: sender}
}

// CanHandle implements UnsubscribeExecutor.
func (m *MailtoExecutor) CanHandle(lu *models.ListUnsubscribe) bool {
	return lu != nil && lu.Mailto != ""
}

// Execute implements UnsubscribeExecutor.
func (m *MailtoExecutor) Execute(ctx context.Context, lu *models.ListUnsubscribe, msg *models.Message) error {
	parsed, err := url.Parse(lu.Mailto)
	if err != nil {
		return fmt.Errorf("mailto parse: %w", err)
	}

	to := parsed.Opaque
	if to == "" {
		to = parsed.Host
	}
	subject := parsed.Query().Get("subject")
	body := parsed.Query().Get("body")

	// TODO: resolve which account to send from (msg.AccountID)
	if msg.AccountID == "" {
		return fmt.Errorf("mailto: need account context to send")
	}

	return m.sender.SendMail(ctx, msg.AccountID, to, subject, body)
}

// Ensure MailtoExecutor implements UnsubscribeExecutor.
var _ interactors.UnsubscribeExecutor = (*MailtoExecutor)(nil)
