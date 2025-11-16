package fileops

import (
	"os"

	"mcp-file-manager/internal/utils"
)

func WriteFile(filename, content string) error {
	path, err := utils.SafeJoin(utils.BaseDir, filename)
	if err != nil {
		return err
	}

	return os.WriteFile(path, []byte(content), 0644)
}
