package fileops

import (
	"os"

	"mcp-file-manager/internal/utils"
)

func ReadFile(filename string) (map[string]string, error) {
	path, err := utils.SafeJoin(utils.BaseDir, filename)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return map[string]string{
		"file":    filename,
		"content": string(data),
	}, nil
}
