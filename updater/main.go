package main

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Built-in version of the updater - update this when releasing new updater versions
const updaterVersion = "1.0.0"

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("=== eLogika2 Updater ===")
	log.Printf("Updater version: %s", updaterVersion)

	// Load configuration
	config, err := loadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	log.Printf("Configuration loaded - Owner: %s, Repo: %s", config.GitHub.Owner, config.GitHub.Repo)

	// Step 1: Check for updater self-update
	log.Println("Step 1: Checking for updater updates...")
	if err := checkAndSelfUpdate(config); err != nil {
		log.Printf("Warning: Self-update check failed: %v", err)
		// Continue anyway - don't fail the entire process
	}

	// Step 2: Check for application updates
	log.Println("Step 2: Checking for application updates...")
	if err := checkAndUpdateApplication(config); err != nil {
		log.Fatalf("Application update failed: %v", err)
	}

	// Step 3: Reset IIS
	log.Println("Step 3: Resetting IIS...")
	if err := runIISReset(); err != nil {
		log.Printf("Warning: IIS reset failed: %v", err)
	}

	log.Println("Update process completed successfully!")
}

// checkAndSelfUpdate checks if the updater needs to update itself
func checkAndSelfUpdate(config *Config) error {
	release, err := getLatestRelease(config)
	if err != nil {
		return fmt.Errorf("failed to get latest release: %w", err)
	}

	// If no releases exist, skip update
	if release == nil {
		log.Println("No releases found in repository, skipping updater update")
		return nil
	}

	// Find updater asset in the release
	var updaterAssetURL string
	for _, asset := range release.Assets {
		if strings.Contains(strings.ToLower(asset.Name), "updater") &&
			strings.HasSuffix(strings.ToLower(asset.Name), ".exe") {
			updaterAssetURL = asset.BrowserDownloadURL
			break
		}
	}

	if updaterAssetURL == "" {
		log.Println("No updater asset found in the latest release, continuing with current version")
		return nil
	}

	// Compare versions (using tag as the version reference)
	latestVersion := strings.TrimPrefix(release.TagName, "v")
	currentVersion := strings.TrimPrefix(updaterVersion, "v")

	if latestVersion == currentVersion {
		log.Printf("Updater is already at the latest version (%s)", updaterVersion)
		return nil
	}

	log.Printf("New updater version available: %s (current: %s)", latestVersion, currentVersion)
	log.Println("Starting self-update process...")

	// Get the path of the current executable
	currentExe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}
	currentExe, err = filepath.Abs(currentExe)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Find the asset ID for the updater
	var updaterAssetID int64
	for _, asset := range release.Assets {
		if strings.Contains(strings.ToLower(asset.Name), "updater") &&
			strings.HasSuffix(strings.ToLower(asset.Name), ".exe") {
			updaterAssetID = asset.ID
			break
		}
	}

	// Create temporary file for the new updater
	tempFile := currentExe + ".new"
	if err := downloadFile(updaterAssetURL, tempFile, config.GitHub.APIKey, updaterAssetID, config.GitHub.Owner, config.GitHub.Repo); err != nil {
		os.Remove(tempFile)
		return fmt.Errorf("failed to download new updater: %w", err)
	}

	// Rename current executable to .old (Windows rename trick)
	oldFile := currentExe + ".old"

	// Remove old backup if it exists
	os.Remove(oldFile)

	// Rename current to old
	if err := os.Rename(currentExe, oldFile); err != nil {
		os.Remove(tempFile)
		return fmt.Errorf("failed to rename current executable: %w", err)
	}

	// Rename new to current
	if err := os.Rename(tempFile, currentExe); err != nil {
		// Try to restore the old executable
		os.Rename(oldFile, currentExe)
		return fmt.Errorf("failed to rename new executable: %w", err)
	}

	log.Println("Self-update completed. Restarting updater...")

	// Restart the updater
	cmd := exec.Command(currentExe, os.Args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to restart updater: %w", err)
	}

	// Exit the current process
	os.Exit(0)
	return nil
}

// checkAndUpdateApplication checks if the application needs to be updated
func checkAndUpdateApplication(config *Config) error {
	release, err := getLatestRelease(config)
	if err != nil {
		return fmt.Errorf("failed to get latest release: %w", err)
	}

	// If no releases exist, skip update
	if release == nil {
		log.Println("No releases found in repository, skipping application update")
		return nil
	}

	latestTag := release.TagName
	log.Printf("Latest release tag: %s", latestTag)

	// Read current application version
	currentVersion := ""
	if data, err := os.ReadFile(config.Paths.VersionFile); err == nil {
		currentVersion = strings.TrimSpace(string(data))
		log.Printf("Current application version: %s", currentVersion)
	} else {
		log.Printf("Warning: Could not read version file: %v", err)
		log.Println("Will proceed with download as version is unknown")
	}

	// Compare versions
	if currentVersion == latestTag {
		log.Println("Application is already at the latest version")
		return nil
	}

	log.Printf("Application update available: %s -> %s", currentVersion, latestTag)
	log.Println("Starting application download...")

	// Find the zip assets in the release (expecting 2 zips)
	var zipURLs []string
	for _, asset := range release.Assets {
		if strings.HasSuffix(strings.ToLower(asset.Name), ".zip") {
			zipURLs = append(zipURLs, asset.BrowserDownloadURL)
			log.Printf("Found zip asset: %s", asset.Name)
		}
	}

	if len(zipURLs) == 0 {
		return fmt.Errorf("no zip files found in the latest release")
	}

	// Create version directory
	versionDir := filepath.Join(config.Paths.InstallPath, latestTag)
	if err := os.MkdirAll(versionDir, 0755); err != nil {
		return fmt.Errorf("failed to create version directory: %w", err)
	}

	// Download each zip file
	for i, zipURL := range zipURLs {
		// Extract filename from URL
		parts := strings.Split(zipURL, "/")
		filename := parts[len(parts)-1]

		// Find the asset ID for this zip
		var assetID int64
		for _, asset := range release.Assets {
			if asset.Name == filename {
				assetID = asset.ID
				break
			}
		}

		destPath := filepath.Join(versionDir, filename)
		log.Printf("Downloading zip %d/%d: %s", i+1, len(zipURLs), filename)

		if err := downloadFile(zipURL, destPath, config.GitHub.APIKey, assetID, config.GitHub.Owner, config.GitHub.Repo); err != nil {
			return fmt.Errorf("failed to download %s: %w", filename, err)
		}

		log.Printf("Successfully downloaded: %s", destPath)
	}

	log.Printf("All application files downloaded to: %s", versionDir)

	// Extract the downloaded zip files
	log.Println("Extracting downloaded files...")
	if err := extractZipFiles(config, versionDir); err != nil {
		return fmt.Errorf("failed to extract zip files: %w", err)
	}

	// Copy public assets to version's public folder
	log.Println("Copying public assets...")
	if err := copyPublicAssets(config, versionDir); err != nil {
		log.Printf("Warning: Failed to copy public assets: %v", err)
	}

	// Copy assets_back to version folder root
	log.Println("Copying assets_back to version folder...")
	if err := copyAssetsBack(config, versionDir); err != nil {
		log.Printf("Warning: Failed to copy assets_back: %v", err)
	}

	// Run the migrator
	log.Println("Running database migrator...")
	if err := runMigrator(config, versionDir); err != nil {
		log.Printf("Warning: Migrator failed: %v", err)
	}

	// Update the current symlink
	log.Println("Updating current symlink...")
	if err := updateCurrentSymlink(config, versionDir); err != nil {
		log.Printf("Warning: Failed to update symlink: %v", err)
	}

	// Update the version file
	if err := os.MkdirAll(filepath.Dir(config.Paths.VersionFile), 0755); err != nil {
		log.Printf("Warning: Could not create version file directory: %v", err)
	} else if err := os.WriteFile(config.Paths.VersionFile, []byte(latestTag), 0644); err != nil {
		log.Printf("Warning: Could not update version file: %v", err)
	} else {
		log.Printf("Updated version file to: %s", latestTag)
	}

	// Clean up old backup file if it exists
	currentExe, _ := os.Executable()
	if currentExe != "" {
		currentExe, _ = filepath.Abs(currentExe)
		os.Remove(currentExe + ".old")
	}

	return nil
}

// extractZipFiles extracts the downloaded zip files according to the requirements
func extractZipFiles(config *Config, versionDir string) error {
	// Find the zip files in the version directory
	entries, err := os.ReadDir(versionDir)
	if err != nil {
		return fmt.Errorf("failed to read version directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".zip") {
			continue
		}

		zipPath := filepath.Join(versionDir, entry.Name())
		log.Printf("Extracting: %s", entry.Name())

		if strings.Contains(strings.ToLower(entry.Name()), "front") {
			// Frontend zip: extract frontend/build to public folder
			if err := extractFrontendZip(zipPath, versionDir); err != nil {
				return fmt.Errorf("failed to extract frontend zip: %w", err)
			}
		} else if strings.Contains(strings.ToLower(entry.Name()), "back") {
			// Server zip: extract backend contents next to the zip
			if err := extractServerZip(zipPath, versionDir); err != nil {
				return fmt.Errorf("failed to extract server zip: %w", err)
			}
		}
	}

	return nil
}

// extractFrontendZip extracts frontend/build from the zip to a public folder
func extractFrontendZip(zipPath, destDir string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("failed to open zip: %w", err)
	}
	defer reader.Close()

	publicDir := filepath.Join(destDir, "public")
	if err := os.MkdirAll(publicDir, 0755); err != nil {
		return fmt.Errorf("failed to create public directory: %w", err)
	}

	for _, file := range reader.File {
		// Only extract files from frontend/build directory
		if !strings.HasPrefix(file.Name, "dist/public/") {
			continue
		}

		// Calculate the relative path within frontend/build
		relPath := strings.TrimPrefix(file.Name, "dist/public/")
		if relPath == "" {
			continue
		}

		destPath := filepath.Join(publicDir, relPath)

		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(destPath, file.Mode()); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}
			continue
		}

		// Create parent directory if needed
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return fmt.Errorf("failed to create parent directory: %w", err)
		}

		// Extract the file
		if err := extractFile(file, destPath); err != nil {
			return fmt.Errorf("failed to extract %s: %w", file.Name, err)
		}

		log.Printf("Extracted: %s", relPath)
	}

	log.Printf("Frontend extracted to: %s", publicDir)
	return nil
}

// extractServerZip extracts backend contents next to the zip
func extractServerZip(zipPath, destDir string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("failed to open zip: %w", err)
	}
	defer reader.Close()

	for _, file := range reader.File {
		// Only extract files from backend directory
		if !strings.HasPrefix(file.Name, "dist/") {
			continue
		}

		// Calculate the relative path within backend
		relPath := strings.TrimPrefix(file.Name, "dist/")
		if relPath == "" {
			continue
		}

		destPath := filepath.Join(destDir, relPath)

		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(destPath, file.Mode()); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}
			continue
		}

		// Create parent directory if needed
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return fmt.Errorf("failed to create parent directory: %w", err)
		}

		// Extract the file
		if err := extractFile(file, destPath); err != nil {
			return fmt.Errorf("failed to extract %s: %w", file.Name, err)
		}

		log.Printf("Extracted: %s", relPath)
	}

	log.Printf("Server files extracted to: %s", destDir)
	return nil
}

// extractFile extracts a single file from a zip archive
func extractFile(file *zip.File, destPath string) error {
	rc, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file in zip: %w", err)
	}
	defer rc.Close()

	outFile, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer outFile.Close()

	if _, err := io.Copy(outFile, rc); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// runMigrator runs the elogika2-migrator.exe in the version folder
func runMigrator(config *Config, versionDir string) error {
	migratorPath := filepath.Join(versionDir, "elogika2-migrator.exe")

	if _, err := os.Stat(migratorPath); os.IsNotExist(err) {
		log.Println("Migrator not found, skipping migration")
		return nil
	}

	log.Printf("Running migrator: %s", migratorPath)

	cmd := exec.Command(migratorPath)
	cmd.Dir = versionDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("migrator failed: %w", err)
	}

	log.Println("Migration completed successfully")
	return nil
}

// copyPublicAssets copies files from public_assets folder to version's public folder
func copyPublicAssets(config *Config, versionDir string) error {
	if config.Paths.PublicAssets == "" {
		log.Println("No public assets folder configured, skipping")
		return nil
	}

	publicAssetsDir := config.Paths.PublicAssets
	publicDir := filepath.Join(versionDir, "public")

	// Check if public_assets directory exists
	if _, err := os.Stat(publicAssetsDir); os.IsNotExist(err) {
		log.Printf("Public assets folder does not exist: %s", publicAssetsDir)
		return nil
	}

	// Create public directory if it doesn't exist
	if err := os.MkdirAll(publicDir, 0755); err != nil {
		return fmt.Errorf("failed to create public directory: %w", err)
	}

	// Copy all files from public_assets to public
	if err := copyDirectory(publicAssetsDir, publicDir); err != nil {
		return fmt.Errorf("failed to copy public assets: %w", err)
	}

	log.Printf("Copied public assets to: %s", publicDir)
	return nil
}

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return fmt.Errorf("failed to copy file contents: %w", err)
	}

	return nil
}

// copyDirectory recursively copies all files and subdirectories from src to dst
func copyDirectory(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return fmt.Errorf("failed to read source directory: %w", err)
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			// Create subdirectory and copy its contents
			if err := os.MkdirAll(dstPath, 0755); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}
			if err := copyDirectory(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			// Copy file
			if err := copyFile(srcPath, dstPath); err != nil {
				log.Printf("Warning: Failed to copy %s: %v", entry.Name(), err)
				continue
			}
			log.Printf("Copied: %s", entry.Name())
		}
	}

	return nil
}

// copyAssetsBack copies files from assets_back folder to version folder root
func copyAssetsBack(config *Config, versionDir string) error {
	if config.Paths.AssetsBack == "" {
		log.Println("No assets_back folder configured, skipping")
		return nil
	}

	assetsBackDir := config.Paths.AssetsBack

	// Check if assets_back directory exists
	if _, err := os.Stat(assetsBackDir); os.IsNotExist(err) {
		log.Printf("Assets_back folder does not exist: %s", assetsBackDir)
		return nil
	}

	// Copy all files from assets_back to version folder root
	if err := copyDirectory(assetsBackDir, versionDir); err != nil {
		return fmt.Errorf("failed to copy assets_back: %w", err)
	}

	log.Printf("Copied assets_back to: %s", versionDir)
	return nil
}

// updateCurrentSymlink creates or updates a symlink pointing to the current version
func updateCurrentSymlink(config *Config, versionDir string) error {
	if config.Paths.CurrentSymlink == "" {
		log.Println("No symlink path configured, skipping symlink update")
		return nil
	}

	symlinkPath := config.Paths.CurrentSymlink

	// Stop the service before updating symlink
	if config.Service.Name != "" {
		log.Println("Stopping service before symlink update...")
		if err := runNssmCommand("stop", config.Service.Name); err != nil {
			log.Printf("Warning: Failed to stop service: %v", err)
		}

		// Wait 5 seconds to allow the service to cleanly release all handles/ports
		log.Println("Waiting 15 seconds for service to fully stop...")
		time.Sleep(15 * time.Second)
	}

	// Remove existing symlink or directory if it exists
	if info, err := os.Lstat(symlinkPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			// It's a symlink, remove it
			if err := os.Remove(symlinkPath); err != nil {
				return fmt.Errorf("failed to remove existing symlink: %w", err)
			}
			log.Printf("Removed existing symlink: %s", symlinkPath)
		} else if info.IsDir() {
			// It's a directory, remove it
			if err := os.RemoveAll(symlinkPath); err != nil {
				return fmt.Errorf("failed to remove existing directory: %w", err)
			}
			log.Printf("Removed existing directory: %s", symlinkPath)
		}
	}

	// Create parent directory if needed
	parentDir := filepath.Dir(symlinkPath)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return fmt.Errorf("failed to create parent directory: %w", err)
	}

	// Create the symlink
	// On Windows, this requires administrator privileges or developer mode
	if err := os.Symlink(versionDir, symlinkPath); err != nil {
		// If symlink fails, try using mklink command as fallback
		log.Printf("os.Symlink failed, trying mklink command: %v", err)
		if err := createSymlinkWithCommand(versionDir, symlinkPath); err != nil {
			return fmt.Errorf("failed to create symlink: %w", err)
		}
	}

	log.Printf("Created symlink: %s -> %s", symlinkPath, versionDir)

	// Short pause before starting the service to ensure the symlink is fully recognized
	time.Sleep(15 * time.Second)

	// Start the service after updating symlink
	if config.Service.Name != "" {
		log.Println("Starting service after symlink update...")
		if err := runNssmCommand("start", config.Service.Name); err != nil {
			log.Printf("Warning: Failed to start service: %v", err)
		}
	}

	return nil
}

// runNssmCommand runs an NSSM command (start/stop) for the specified service
func runNssmCommand(action, serviceName string) error {
	nssmPath := filepath.Join(".", "nssm", "nssm.exe")

	// Check if nssm exists
	if _, err := os.Stat(nssmPath); os.IsNotExist(err) {
		return fmt.Errorf("nssm not found at %s", nssmPath)
	}

	cmd := exec.Command(nssmPath, action, serviceName)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("nssm %s %s failed: %w", action, serviceName, err)
	}

	log.Printf("Successfully ran nssm %s %s", action, serviceName)
	return nil
}

// runIISReset executes the Windows iisreset command
func runIISReset() error {
	cmd := exec.Command("iisreset")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("iisreset failed: %w", err)
	}

	log.Println("IIS was successfully reset")
	return nil
}

// createSymlinkWithCommand uses the Windows mklink command to create a symlink
func createSymlinkWithCommand(target, linkPath string) error {
	cmd := exec.Command("cmd", "/c", "mklink", "/D", linkPath, target)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// versionCheck is a utility function that can be called to verify the updater version
func versionCheck(ctx context.Context, config *Config) error {
	release, err := getLatestRelease(config)
	if err != nil {
		return err
	}

	log.Printf("Latest GitHub version: %s", release.TagName)
	log.Printf("Built-in updater version: %s", updaterVersion)

	return nil
}
