package fileops

import (
	"os"

	"mcp-file-manager/internal/utils"
)

func CreateDir(name string) error {
	path, err := utils.SafeJoin(utils.BaseDir, name)
	if err != nil {
		return err
	}

	return os.MkdirAll(path, 0755)
}
