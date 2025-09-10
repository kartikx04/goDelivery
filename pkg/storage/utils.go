package storage

import (
	"log"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

func createUploadDirectory(basePath string) string {
	// If the path is not absolute, put it inside the user's home directory
	if !filepath.IsAbs(basePath) {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Fatalf("Could not find user home directory: %v", err)
		}
		basePath = filepath.Join(homeDir, basePath)
	}

	// Create directory if it doesn’t exist
	if err := os.MkdirAll(basePath, 0755); err != nil {
		log.Fatalf("Failed to create directory %s: %v", basePath, err)
	}

	return basePath
}

func resolvePath(path string) string {
	// Replace $USER manually
	if strings.Contains(path, "$USER") {
		u, _ := user.Current()
		path = strings.ReplaceAll(path, "$USER", u.Username)
	}

	// Replace $HOME
	if strings.Contains(path, "$HOME") {
		home, _ := os.UserHomeDir()
		path = strings.ReplaceAll(path, "$HOME", home)
	}

	return filepath.Clean(path)
}
