package models

import "time"

// Account represents a connected email account.
type Account struct {
	ID           string    `json:"id"`
	Provider     string    `json:"provider"` // gmail, outlook, imap
	Email        string    `json:"email"`
	ClientID     string    `json:"client_id,omitempty"`     // OAuth (user-provided)
	ClientSecret string    `json:"client_secret,omitempty"`  // OAuth
	Token        *Token    `json:"token,omitempty"`
	IMAPHost  string    `json:"imap_host,omitempty"`
	IMAPUser  string    `json:"imap_user,omitempty"`
	IMAPPass  string    `json:"imap_pass,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// SetCreatedAt initializes CreatedAt if zero.
func (a *Account) SetCreatedAt() {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now()
	}
}

// Token holds OAuth token data.
type Token struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	Expiry       time.Time `json:"expiry,omitempty"`
}

// Message represents an email message.
type Message struct {
	ID              string
	AccountID       string
	From            string
	Subject         string
	ReceivedAt      time.Time
	Headers         map[string]string
	ListUnsubscribe *ListUnsubscribe
	BodySnippet     string
}

// ListUnsubscribe represents parsed List-Unsubscribe header(s).
type ListUnsubscribe struct {
	Mailto      string   `json:"mailto"`       // mailto:unsub@example.com?subject=...
	URLs        []string `json:"urls"`         // https://... unsubscribe links
	OneClick    bool     `json:"one_click"`    // List-Unsubscribe-Post: List-Unsubscribe=One-Click
	OneClickURL string   `json:"one_click_url"` // URL for one-click POST (usually first in URLs when OneClick is true)
}

// Subscription represents a discovered subscription from an email.
type Subscription struct {
	ID          string          `json:"id"`
	AccountID   string          `json:"account_id"`
	MessageID   string          `json:"message_id"`
	Sender      string          `json:"sender"`
	Subject     string          `json:"subject"`
	Unsubscribe *ListUnsubscribe `json:"unsubscribe"`
	ReceivedAt  time.Time       `json:"received_at"`
}
