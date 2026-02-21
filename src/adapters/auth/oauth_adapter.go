package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"

	"github.com/unsubz/unsubz/src/domain/interactors"
	"github.com/unsubz/unsubz/src/domain/models"
)

const (
	gmailRedirectURL = "http://localhost:8080/callback"
	gmailAuthURL     = "https://accounts.google.com/o/oauth2/v2/auth"
	gmailTokenURL    = "https://oauth2.googleapis.com/token"
)

// OAuthAdapter implements AuthFlow for OAuth providers.
type OAuthAdapter struct{}

// NewOAuthAdapter creates a new OAuthAdapter.
func NewOAuthAdapter() *OAuthAdapter {
	return &OAuthAdapter{}
}

// AuthenticateGmail implements AuthFlow.
func (o *OAuthAdapter) AuthenticateGmail(ctx context.Context, clientID, clientSecret string) (*models.Token, string, error) {
	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     google.Endpoint,
		RedirectURL:  gmailRedirectURL,
		Scopes: []string{
			gmail.GmailReadonlyScope,
			gmail.GmailSendScope,
		},
	}

	state, err := randomState()
	if err != nil {
		return nil, "", fmt.Errorf("gmail auth: %w", err)
	}

	authURL := config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent"))

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			errCh <- fmt.Errorf("invalid state")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("Invalid state. Try again."))
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			errCh <- fmt.Errorf("no code in callback")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("Missing authorization code. Try again."))
			return
		}
		codeCh <- code
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<h1>Success!</h1><p>You can close this window and return to the terminal.</p>`))
	})

	srv := &http.Server{Addr: ":8080", Handler: mux}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	openBrowser(authURL)
	fmt.Println("\nOpening browser for authorization...")
	fmt.Println("If the browser didn't open, visit:", authURL)

	var code string
	select {
	case code = <-codeCh:
		// success
	case err := <-errCh:
		shutdownServer(srv)
		return nil, "", fmt.Errorf("gmail auth: %w", err)
	case <-ctx.Done():
		shutdownServer(srv)
		return nil, "", fmt.Errorf("gmail auth: %w", ctx.Err())
	}

	shutdownServer(srv)

	tok, err := config.Exchange(ctx, code)
	if err != nil {
		return nil, "", fmt.Errorf("gmail auth: token exchange: %w", err)
	}

	modelToken := &models.Token{
		AccessToken:  tok.AccessToken,
		RefreshToken: tok.RefreshToken,
		Expiry:       tok.Expiry,
	}

	// Get user email via Gmail API
	client := config.Client(ctx, tok)
	gmailSvc, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return modelToken, "", fmt.Errorf("gmail auth: create service: %w", err)
	}

	profile, err := gmailSvc.Users.GetProfile("me").Context(ctx).Do()
	if err != nil {
		return modelToken, "", fmt.Errorf("gmail auth: get profile: %w", err)
	}

	email := profile.EmailAddress
	return modelToken, email, nil
}

// AuthenticateOutlook implements AuthFlow.
func (o *OAuthAdapter) AuthenticateOutlook(ctx context.Context, clientID, clientSecret string) (*models.Token, string, error) {
	_ = ctx
	_ = clientID
	_ = clientSecret
	return nil, "", fmt.Errorf("outlook OAuth: not implemented (use device code flow)")
}

// AuthenticateIMAP implements AuthFlow.
func (o *OAuthAdapter) AuthenticateIMAP(ctx context.Context) (host, user, pass string, err error) {
	_ = ctx
	return "", "", "", fmt.Errorf("imap: not implemented (prompt for host/user/pass)")
}

// Ensure OAuthAdapter implements AuthFlow.
var _ interactors.AuthFlow = (*OAuthAdapter)(nil)

func randomState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func shutdownServer(srv *http.Server) {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return
	}
	_ = cmd.Start()
}
