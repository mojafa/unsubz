package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/unsubz/unsubz/src/config"
	"github.com/unsubz/unsubz/src/domain/models"
)

// FileStore persists accounts to a JSON file.
type FileStore struct {
	cfg  *config.Config
	path string
}

// NewFileStore creates a new FileStore.
func NewFileStore(cfg *config.Config) *FileStore {
	return &FileStore{
		cfg:  cfg,
		path: filepath.Join(cfg.ConfigDir, "accounts.json"),
	}
}

// lastScanPath returns the path for cached scan results.
func (f *FileStore) lastScanPath() string {
	return filepath.Join(f.cfg.ConfigDir, "last_scan.json")
}

// EnsureDir creates the config directory if it doesn't exist.
func (f *FileStore) EnsureDir() error {
	return os.MkdirAll(f.cfg.ConfigDir, 0755)
}

// data holds the serialized account list.
type data struct {
	Accounts []*models.Account `json:"accounts"`
}

func (f *FileStore) load(ctx context.Context) (*data, error) {
	_ = ctx
	raw, err := os.ReadFile(f.path)
	if err != nil {
		if os.IsNotExist(err) {
			return &data{Accounts: []*models.Account{}}, nil
		}
		return nil, err
	}

	var d data
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	if d.Accounts == nil {
		d.Accounts = []*models.Account{}
	}
	return &d, nil
}

func (f *FileStore) save(ctx context.Context, d *data) error {
	_ = ctx
	if err := f.EnsureDir(); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(f.path, raw, 0600)
}

// SaveAccount implements AccountStore.
func (f *FileStore) SaveAccount(ctx context.Context, account *models.Account) error {
	account.SetCreatedAt()
	d, err := f.load(ctx)
	if err != nil {
		return err
	}

	// Update existing or append
	for i, a := range d.Accounts {
		if a.Provider == account.Provider && a.ID == account.ID {
			d.Accounts[i] = account
			return f.save(ctx, d)
		}
	}
	d.Accounts = append(d.Accounts, account)
	return f.save(ctx, d)
}

// GetAccount implements AccountStore.
func (f *FileStore) GetAccount(ctx context.Context, provider, accountID string) (*models.Account, error) {
	d, err := f.load(ctx)
	if err != nil {
		return nil, err
	}
	for _, a := range d.Accounts {
		if a.Provider == provider && a.ID == accountID {
			return a, nil
		}
	}
	return nil, nil
}

// GetAccountByID implements AccountStore.
func (f *FileStore) GetAccountByID(ctx context.Context, accountID string) (*models.Account, error) {
	d, err := f.load(ctx)
	if err != nil {
		return nil, err
	}
	for _, a := range d.Accounts {
		if a.ID == accountID {
			return a, nil
		}
	}
	return nil, nil
}

// ListAccounts implements AccountStore.
func (f *FileStore) ListAccounts(ctx context.Context) ([]*models.Account, error) {
	d, err := f.load(ctx)
	if err != nil {
		return nil, err
	}
	return d.Accounts, nil
}

// DeleteAccount implements AccountStore.
func (f *FileStore) DeleteAccount(ctx context.Context, provider, accountID string) error {
	d, err := f.load(ctx)
	if err != nil {
		return err
	}
	var filtered []*models.Account
	for _, a := range d.Accounts {
		if !(a.Provider == provider && a.ID == accountID) {
			filtered = append(filtered, a)
		}
	}
	d.Accounts = filtered
	return f.save(ctx, d)
}

// scanCache holds persisted scan results for unsubscribe lookup.
type scanCache struct {
	Subscriptions []*models.Subscription `json:"subscriptions"`
}

// SaveLastScan persists scan results for use by unsubscribe.
func (f *FileStore) SaveLastScan(ctx context.Context, subs []*models.Subscription) error {
	_ = ctx
	if err := f.EnsureDir(); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(&scanCache{Subscriptions: subs}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode last scan: %w", err)
	}
	return os.WriteFile(f.lastScanPath(), raw, 0600)
}

// LoadLastScan loads the most recent scan results.
func (f *FileStore) LoadLastScan(ctx context.Context) ([]*models.Subscription, error) {
	_ = ctx
	raw, err := os.ReadFile(f.lastScanPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read last scan: %w", err)
	}
	var c scanCache
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("decode last scan: %w", err)
	}
	if c.Subscriptions == nil {
		return nil, nil
	}
	return c.Subscriptions, nil
}
