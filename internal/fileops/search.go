package fileops

import (
	"os"
	"strings"

	"mcp-file-manager/internal/utils"
)

func SearchFiles(query string) (map[string][]string, error) {
	entries, err := os.ReadDir(utils.BaseDir)
	if err != nil {
		return nil, err
	}

	var matches []string
	for _, e := range entries {
		if strings.Contains(strings.ToLower(e.Name()), strings.ToLower(query)) {
			matches = append(matches, e.Name())
		}
	}

	return map[string][]string{"matches": matches}, nil
}
