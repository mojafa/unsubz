package interactors

import (
	"context"

	"github.com/unsubz/unsubz/src/domain/models"
	"github.com/unsubz/unsubz/src/domain/unsubscriber"
)

// ScanInteractor scans email accounts for List-Unsubscribe headers.
type ScanInteractor struct {
	store    AccountStore
	providers map[string]EmailProvider // provider -> adapter
}

// NewScanInteractor creates a new ScanInteractor.
func NewScanInteractor(store AccountStore, providers map[string]EmailProvider) *ScanInteractor {
	return &ScanInteractor{
		store:    store,
		providers: providers,
	}
}

// ScanResult holds discovered subscriptions.
type ScanResult struct {
	Subscriptions []*models.Subscription
	Errors        []error
}

// Scan scans all accounts for subscriptions.
func (s *ScanInteractor) Scan(ctx context.Context, limitPerAccount int) (*ScanResult, error) {
	accounts, err := s.store.ListAccounts(ctx)
	if err != nil {
		return nil, err
	}

	result := &ScanResult{}
	for _, acc := range accounts {
		provider, ok := s.providers[acc.Provider]
		if !ok {
			continue
		}

		messages, err := provider.ListMessages(ctx, acc.ID, limitPerAccount)
		if err != nil {
			result.Errors = append(result.Errors, err)
			continue
		}

		for _, msg := range messages {
			lu := unsubscriber.ParseListUnsubscribe(msg.Headers)
			if lu == nil {
				continue
			}
			result.Subscriptions = append(result.Subscriptions, &models.Subscription{
				ID:          msg.ID,
				AccountID:   acc.ID,
				MessageID:   msg.ID,
				Sender:      msg.From,
				Subject:     msg.Subject,
				Unsubscribe: lu,
				ReceivedAt:  msg.ReceivedAt,
			})
		}
	}
	return result, nil
}
