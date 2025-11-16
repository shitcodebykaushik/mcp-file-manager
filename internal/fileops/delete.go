package fileops

import (
	"os"

	"mcp-file-manager/internal/utils"
)

func DeleteFile(name string) error {
	path, err := utils.SafeJoin(utils.BaseDir, name)
	if err != nil {
		return err
	}

	return os.Remove(path)
}
