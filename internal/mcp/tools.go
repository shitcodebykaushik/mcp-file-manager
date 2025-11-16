package mcp

type ToolSpec struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

const (
	ToolListFiles   = "list_files"
	ToolReadFile    = "read_file"
	ToolWriteFile   = "write_file"
	ToolDeleteFile  = "delete_file"
	ToolRenameFile  = "rename_file"
	ToolCreateDir   = "create_directory"
	ToolSearchFiles = "search_files"
)

// Returns tools in the format required by MCP Inspector and VS Code
func GetToolList() []ToolSpec {
	return []ToolSpec{
		{Name: ToolListFiles, Description: "List files"},
		{Name: ToolReadFile, Description: "Read a file"},
		{Name: ToolWriteFile, Description: "Write a file"},
		{Name: ToolDeleteFile, Description: "Delete a file"},
		{Name: ToolRenameFile, Description: "Rename a file"},
		{Name: ToolCreateDir, Description: "Create directory"},
		{Name: ToolSearchFiles, Description: "Search files"},
	}
}
