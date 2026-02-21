package config

import (
	"os"
	"path/filepath"
)

// Config holds application configuration.
type Config struct {
	HomeDir   string
	ConfigDir string
	ConfigFile string
}

// Default returns the default configuration.
func Default() *Config {
	homeDir, _ := os.UserHomeDir()
	configDir := filepath.Join(homeDir, ".unsubz")
	return &Config{
		HomeDir:   homeDir,
		ConfigDir: configDir,
		ConfigFile: filepath.Join(configDir, "config.json"),
	}
}
