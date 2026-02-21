package di

import (
	"context"
	"net/http"

	"github.com/unsubz/unsubz/src/adapters/auth"
	"github.com/unsubz/unsubz/src/adapters/browser"
	"github.com/unsubz/unsubz/src/adapters/email"
	"github.com/unsubz/unsubz/src/adapters/executor"
	"github.com/unsubz/unsubz/src/adapters/storage"
	"github.com/unsubz/unsubz/src/config"
	"github.com/unsubz/unsubz/src/domain/interactors"
)

// Container holds wired dependencies.
type Container struct {
	Cfg                   *config.Config
	Store                 *storage.FileStore
	ScanInteractor        *interactors.ScanInteractor
	AddAccountInteractor  *interactors.AddAccountInteractor
	UnsubscribeInteractor *interactors.UnsubscribeInteractor
}

// NewContainer builds the dependency container.
func NewContainer() (*Container, error) {
	cfg := config.Default()
	store := storage.NewFileStore(cfg)

	if err := store.EnsureDir(); err != nil {
		return nil, err
	}

	// Email providers (stubs for now)
	providers := map[string]interactors.EmailProvider{
		"gmail":   email.NewGmailAdapter(store),
		"outlook": email.NewOutlookAdapter(store),
		"imap":    email.NewIMAPAdapter(store),
	}

	// Auth flow
	authFlow := auth.NewOAuthAdapter()

	// Executors
	oneClick := executor.NewOneClickPost(http.DefaultClient)
	mailSender := executor.NewProviderMailSender(store, providers)
	mailtoExec := executor.NewMailtoExecutor(mailSender)
	browserAdapter := browser.NewChromedpAdapter()
	landingPage := executor.NewLandingPageExecutor(browserAdapter)

	executors := []interactors.UnsubscribeExecutor{
		oneClick,
		mailtoExec,
		landingPage,
	}

	return &Container{
		Cfg:                   cfg,
		Store:                 store,
		ScanInteractor:        interactors.NewScanInteractor(store, providers),
		AddAccountInteractor:  interactors.NewAddAccountInteractor(store, authFlow),
		UnsubscribeInteractor: interactors.NewUnsubscribeInteractor(store, executors, browserAdapter),
	}, nil
}

// Context is used for DI; can be extended later.
func (c *Container) Context() context.Context {
	return context.Background()
}
