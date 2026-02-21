package interactors

import (
	"context"
	"fmt"

	"github.com/unsubz/unsubz/src/domain/models"
)

// UnsubscribeInteractor performs unsubscribe actions.
type UnsubscribeInteractor struct {
	store     AccountStore
	executors []UnsubscribeExecutor
	browser   BrowserAutomation
}

// NewUnsubscribeInteractor creates a new UnsubscribeInteractor.
func NewUnsubscribeInteractor(store AccountStore, executors []UnsubscribeExecutor, browser BrowserAutomation) *UnsubscribeInteractor {
	return &UnsubscribeInteractor{
		store:     store,
		executors: executors,
		browser:   browser,
	}
}

// Unsubscribe executes the unsubscribe for a subscription.
func (u *UnsubscribeInteractor) Unsubscribe(ctx context.Context, sub *models.Subscription) error {
	if sub.Unsubscribe == nil {
		return fmt.Errorf("no unsubscribe info")
	}

	for _, exec := range u.executors {
		if exec.CanHandle(sub.Unsubscribe) {
			// Build minimal message for executor context
			msg := &models.Message{
				ID:         sub.MessageID,
				AccountID:  sub.AccountID,
				From:       sub.Sender,
				Subject:    sub.Subject,
			}
			return exec.Execute(ctx, sub.Unsubscribe, msg)
		}
	}

	return fmt.Errorf("no executor could handle this unsubscribe (try landing page mode)")
}
