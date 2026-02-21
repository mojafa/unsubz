package executor

import (
	"context"

	"github.com/unsubz/unsubz/src/domain/interactors"
)

// ProviderMailSender sends mail via the appropriate EmailProvider.
type ProviderMailSender struct {
	store     interactors.AccountStore
	providers map[string]interactors.EmailProvider
}

// NewProviderMailSender creates a new ProviderMailSender.
func NewProviderMailSender(store interactors.AccountStore, providers map[string]interactors.EmailProvider) *ProviderMailSender {
	return &ProviderMailSender{
		store:     store,
		providers: providers,
	}
}

// SendMail implements MailSender.
func (p *ProviderMailSender) SendMail(ctx context.Context, accountID string, to, subject, body string) error {
	acc, err := p.store.GetAccountByID(ctx, accountID)
	if err != nil || acc == nil {
		return err
	}
	provider, ok := p.providers[acc.Provider]
	if !ok {
		return nil // or err
	}
	return provider.SendMail(ctx, accountID, to, subject, body)
}
