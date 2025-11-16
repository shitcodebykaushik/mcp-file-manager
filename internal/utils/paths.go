package utils

import (
	"os"
	"path/filepath"
)

var BaseDir string

func init() {
	home, _ := os.UserHomeDir()
	BaseDir = filepath.Join(home, "Downloads")
}

// SafeJoin ensures final path is inside BaseDir
func SafeJoin(parts ...string) (string, error) {
	raw := filepath.Join(parts...)
	abs, err := filepath.Abs(raw)
	if err != nil {
		return "", err
	}

	if !filepath.HasPrefix(abs, BaseDir) {
		return "", os.ErrPermission
	}

	return abs, nil
}
