package fileops

import (
	"fmt"
	"os"
	"path/filepath"
)

// Base directory restriction (Downloads)
var baseDir = filepath.Join(os.Getenv("HOME"), "Downloads")

func CreateDirectory(name string) error {
	if name == "" {
		return fmt.Errorf("directory name is required")
	}

	target := filepath.Join(baseDir, name)

	// Prevent escaping the base folder
	if !filepath.HasPrefix(target, baseDir) {
		return fmt.Errorf("invalid directory path")
	}

	err := os.MkdirAll(target, 0755)
	if err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}

	return nil
}
