package interactors

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/unsubz/unsubz/src/domain/models"
)

// AddAccountInteractor handles adding new email accounts.
type AddAccountInteractor struct {
	store    AccountStore
	authFlow AuthFlow
}

// AuthFlow runs OAuth or credential collection for a provider.
type AuthFlow interface {
	AuthenticateGmail(ctx context.Context, clientID, clientSecret string) (*models.Token, string, error)
	AuthenticateOutlook(ctx context.Context, clientID, clientSecret string) (*models.Token, string, error)
	AuthenticateIMAP(ctx context.Context) (host, user, pass string, err error)
}

// NewAddAccountInteractor creates a new AddAccountInteractor.
func NewAddAccountInteractor(store AccountStore, authFlow AuthFlow) *AddAccountInteractor {
	return &AddAccountInteractor{
		store:    store,
		authFlow: authFlow,
	}
}

// AddGmail adds a Gmail account via OAuth.
func (a *AddAccountInteractor) AddGmail(ctx context.Context, clientID, clientSecret string) error {
	token, email, err := a.authFlow.AuthenticateGmail(ctx, clientID, clientSecret)
	if err != nil {
		return fmt.Errorf("gmail auth: %w", err)
	}

	account := &models.Account{
		ID:           uuid.New().String(),
		Provider:     "gmail",
		Email:        email,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Token:        token,
	}
	return a.store.SaveAccount(ctx, account)
}

// AddOutlook adds an Outlook account via OAuth.
func (a *AddAccountInteractor) AddOutlook(ctx context.Context, clientID, clientSecret string) error {
	token, email, err := a.authFlow.AuthenticateOutlook(ctx, clientID, clientSecret)
	if err != nil {
		return fmt.Errorf("outlook auth: %w", err)
	}

	account := &models.Account{
		ID:           uuid.New().String(),
		Provider:     "outlook",
		Email:        email,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Token:        token,
	}
	return a.store.SaveAccount(ctx, account)
}

// AddIMAP adds an IMAP account.
func (a *AddAccountInteractor) AddIMAP(ctx context.Context) error {
	host, user, pass, err := a.authFlow.AuthenticateIMAP(ctx)
	if err != nil {
		return fmt.Errorf("imap auth: %w", err)
	}

	account := &models.Account{
		ID:        uuid.New().String(),
		Provider:  "imap",
		Email:     user,
		IMAPHost:  host,
		IMAPUser:  user,
		IMAPPass:  pass,
	}
	return a.store.SaveAccount(ctx, account)
}
