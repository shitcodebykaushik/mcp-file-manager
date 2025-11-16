package fileops

import (
	"os"

	"mcp-file-manager/internal/utils"
)

func ListFiles() (map[string][]string, error) {
	entries, err := os.ReadDir(utils.BaseDir)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, e := range entries {
		files = append(files, e.Name())
	}

	return map[string][]string{"files": files}, nil
}
