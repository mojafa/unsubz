package interactors

import (
	"context"

	"github.com/unsubz/unsubz/src/domain/models"
)

// EmailProvider fetches messages and parses headers from an email provider.
type EmailProvider interface {
	ListMessages(ctx context.Context, accountID string, limit int) ([]*models.Message, error)
	GetMessage(ctx context.Context, accountID string, msgID string) (*models.Message, error)
	SendMail(ctx context.Context, accountID string, to, subject, body string) error
}

// UnsubscribeExecutor performs an unsubscribe action.
type UnsubscribeExecutor interface {
	CanHandle(lu *models.ListUnsubscribe) bool
	Execute(ctx context.Context, lu *models.ListUnsubscribe, msg *models.Message) error
}

// BrowserAutomation controls a headless browser for landing-page flows.
type BrowserAutomation interface {
	Navigate(ctx context.Context, url string) error
	Click(ctx context.Context, selector string) error
	Fill(ctx context.Context, selector, value string) error
	Screenshot(ctx context.Context) ([]byte, error)
	Close(ctx context.Context) error
}

// AccountStore persists accounts and tokens.
type AccountStore interface {
	SaveAccount(ctx context.Context, account *models.Account) error
	GetAccount(ctx context.Context, provider, accountID string) (*models.Account, error)
	GetAccountByID(ctx context.Context, accountID string) (*models.Account, error)
	ListAccounts(ctx context.Context) ([]*models.Account, error)
	DeleteAccount(ctx context.Context, provider, accountID string) error
}
