package fileops

import (
	"os"

	"mcp-file-manager/internal/utils"
)

func RenameFile(old, new string) error {
	oldPath, err := utils.SafeJoin(utils.BaseDir, old)
	if err != nil {
		return err
	}
	newPath, err := utils.SafeJoin(utils.BaseDir, new)
	if err != nil {
		return err
	}

	return os.Rename(oldPath, newPath)
}
