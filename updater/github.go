package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// GitHubRelease represents a GitHub release
type GitHubRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		ID                 int64  `json:"id"`
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// getLatestRelease fetches the latest release from GitHub
func getLatestRelease(config *Config) (*GitHubRelease, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", config.GitHub.Owner, config.GitHub.Repo)

	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "eLogika2-Updater")

	// Add authentication if API key is provided
	if config.GitHub.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+config.GitHub.APIKey)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch release: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// No releases found - return nil release (not an error)
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var release GitHubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &release, nil
}

// downloadFile downloads a file from the given URL to the specified path
// For private repos, assetID should be provided to use the API endpoint
func downloadFile(url, destPath string, apiKey string, assetID int64, owner string, repo string) error {
	log.Printf("Downloading: %s", url)

	// For private repositories with API key, use the API endpoint
	downloadURL := url
	if apiKey != "" && assetID > 0 {
		downloadURL = fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/assets/%d", owner, repo, assetID)
		log.Printf("Using API endpoint for private repo: %s", downloadURL)
	}

	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest("GET", downloadURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "eLogika2-Updater")

	// Add authentication if API key is provided
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
		// For private repo asset downloads, we need this accept header
		if assetID > 0 {
			req.Header.Set("Accept", "application/octet-stream")
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned status %d", resp.StatusCode)
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Create the file
	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()

	// Copy the content
	written, err := io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to save file: %w", err)
	}

	log.Printf("Downloaded %d bytes to %s", written, destPath)
	return nil
}

// findAssetByName searches for an asset by name substring match
func findAssetByName(assets []struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}, nameContains string) *struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
} {
	for i := range assets {
		if strings.Contains(strings.ToLower(assets[i].Name), strings.ToLower(nameContains)) {
			return &assets[i]
		}
	}
	return nil
}

// findZipAssets returns all zip assets from a release
func findZipAssets(assets []struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}) []string {
	var zipURLs []string
	for _, asset := range assets {
		if strings.HasSuffix(strings.ToLower(asset.Name), ".zip") {
			zipURLs = append(zipURLs, asset.BrowserDownloadURL)
			log.Printf("Found zip asset: %s", asset.Name)
		}
	}
	return zipURLs
}
