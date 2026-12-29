package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	APIKey string `json:"api_key"`
}

func getConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	configDir := filepath.Join(home, ".config", "dnsaudit")

	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(configDir, "config.json"), nil
}

// Load reads the API key from env or config file
func Load() (string, error) {
	// 1. Check environment variable first
	apiKey := os.Getenv("DNSAUDIT_API_KEY")
	if apiKey != "" {
		return apiKey, nil
	}

	// 2. Fallback to config file
	configPath, err := getConfigPath()
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil // No config file yet
		}
		return "", err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return "", err
	}
	return cfg.APIKey, nil
}

// Save writes the API key to the config file
func Save(apiKey string) error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	cfg := Config{APIKey: apiKey}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return err
	}

	fmt.Printf("API Key saved to %s\n", configPath)
	return nil
}

// BaseURL returns the API base URL from DNSAUDIT_BASE_URL, or fallback when it is not set.
// The API key goes in every request, so plain http is only accepted for a local host.
func BaseURL(fallback string) (string, error) {
	raw := strings.TrimRight(strings.TrimSpace(os.Getenv("DNSAUDIT_BASE_URL")), "/")
	if raw == "" {
		return fallback, nil
	}
	u, err := url.Parse(raw)
	if err == nil && u.Hostname() != "" {
		host := u.Hostname()
		local := host == "localhost" || host == "127.0.0.1" || host == "::1"
		if u.Scheme == "https" || (u.Scheme == "http" && local) {
			return raw, nil
		}
	}
	return "", fmt.Errorf("invalid DNSAUDIT_BASE_URL %q, use an https URL, for example %s", raw, fallback)
}
