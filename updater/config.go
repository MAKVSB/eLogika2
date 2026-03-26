package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config represents the updater configuration
type Config struct {
	GitHub struct {
		Owner  string `json:"owner"`
		Repo   string `json:"repo"`
		APIKey string `json:"apiKey"`
	} `json:"github"`
	Service struct {
		Name string `json:"name"`
	} `json:"service"`
	Paths struct {
		CurrentSymlink string `json:"currentSymlink"`
		VersionFile    string `json:"versionFile"`
		InstallPath    string `json:"installPath"`
		PublicAssets   string `json:"publicAssets"`
		AssetsBack     string `json:"assetsBack"`
	} `json:"paths"`
}

// loadConfig reads the configuration from update-config.json
func loadConfig() (*Config, error) {
	configPath := filepath.Join(filepath.Dir(os.Args[0]), "update-config.json")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// Try current directory
		configPath = "update-config.json"
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}
