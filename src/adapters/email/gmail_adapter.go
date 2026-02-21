package email

import (
	"context"
	"fmt"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"

	"github.com/unsubz/unsubz/src/domain/models"
)

// GmailAdapter implements EmailProvider for Gmail via Gmail API.
type GmailAdapter struct {
	store AccountStore
}

// AccountStore is the minimal interface needed for token lookup.
type AccountStore interface {
	GetAccount(ctx context.Context, provider, accountID string) (*models.Account, error)
}

// NewGmailAdapter creates a new GmailAdapter.
func NewGmailAdapter(store AccountStore) *GmailAdapter {
	return &GmailAdapter{store: store}
}

// ListMessages implements EmailProvider.
func (g *GmailAdapter) ListMessages(ctx context.Context, accountID string, limit int) ([]*models.Message, error) {
	acc, err := g.store.GetAccount(ctx, "gmail", accountID)
	if err != nil || acc == nil {
		return nil, fmt.Errorf("gmail: account not found")
	}
	if acc.Token == nil {
		return nil, fmt.Errorf("gmail: no token, re-add account")
	}

	config := &oauth2.Config{
		ClientID:     acc.ClientID,
		ClientSecret: acc.ClientSecret,
		Endpoint:     google.Endpoint,
		RedirectURL:  "http://localhost:8080/callback",
		Scopes:       []string{gmail.GmailReadonlyScope, gmail.GmailSendScope},
	}

	tok := &oauth2.Token{
		AccessToken:  acc.Token.AccessToken,
		RefreshToken: acc.Token.RefreshToken,
		Expiry:       acc.Token.Expiry,
	}

	client := config.Client(ctx, tok)
	svc, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("gmail: create service: %w", err)
	}

	const pageSize = 500 // Gmail API max per request
	var messageIDs []string
	var pageToken string

	for len(messageIDs) < limit {
		pageLimit := limit - len(messageIDs)
		if pageLimit > pageSize {
			pageLimit = pageSize
		}

		call := svc.Users.Messages.List("me").MaxResults(int64(pageLimit))
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}
		resp, err := call.Context(ctx).Do()
		if err != nil {
			return nil, fmt.Errorf("gmail: list messages: %w", err)
		}

		for _, m := range resp.Messages {
			messageIDs = append(messageIDs, m.Id)
		}

		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}

	var messages []*models.Message
	for _, id := range messageIDs {
		msg, err := g.getMessage(ctx, svc, id, accountID)
		if err != nil {
			continue
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

func (g *GmailAdapter) getMessage(ctx context.Context, svc *gmail.Service, msgID, accountID string) (*models.Message, error) {
	msg, err := svc.Users.Messages.Get("me", msgID).Format("metadata").Context(ctx).Do()
	if err != nil {
		return nil, err
	}

	headers := make(map[string]string)
	for _, h := range msg.Payload.Headers {
		headers[strings.ToLower(h.Name)] = h.Value
	}

	receivedAt := time.Time{}
	if date := headers["date"]; date != "" {
		for _, layout := range []string{
			time.RFC1123Z, time.RFC1123,
			"Mon, 2 Jan 2006 15:04:05 -0700",
			"2 Jan 2006 15:04:05 -0700",
		} {
			if t, err := time.Parse(layout, date); err == nil {
				receivedAt = t
				break
			}
		}
	}

	return &models.Message{
		ID:         msg.Id,
		AccountID:  accountID,
		From:       headers["from"],
		Subject:    headers["subject"],
		ReceivedAt: receivedAt,
		Headers:    headers,
	}, nil
}

// GetMessage implements EmailProvider.
func (g *GmailAdapter) GetMessage(ctx context.Context, accountID string, msgID string) (*models.Message, error) {
	acc, err := g.store.GetAccount(ctx, "gmail", accountID)
	if err != nil || acc == nil || acc.Token == nil {
		return nil, fmt.Errorf("gmail: account not found")
	}

	config := &oauth2.Config{
		ClientID:     acc.ClientID,
		ClientSecret: acc.ClientSecret,
		Endpoint:     google.Endpoint,
		RedirectURL:  "http://localhost:8080/callback",
		Scopes:       []string{gmail.GmailReadonlyScope, gmail.GmailSendScope},
	}

	tok := &oauth2.Token{
		AccessToken:  acc.Token.AccessToken,
		RefreshToken: acc.Token.RefreshToken,
		Expiry:       acc.Token.Expiry,
	}

	client := config.Client(ctx, tok)
	svc, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, err
	}

	return g.getMessage(ctx, svc, msgID, accountID)
}

// SendMail implements EmailProvider.
func (g *GmailAdapter) SendMail(ctx context.Context, accountID string, to, subject, body string) error {
	_ = ctx
	_ = accountID
	_ = to
	_ = subject
	_ = body
	return fmt.Errorf("gmail send: not implemented")
}
