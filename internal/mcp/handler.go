package mcp

import (
	"encoding/json"
	"mcp-file-manager/internal/fileops"
)

// HandleRPCRequest routes MCP methods and returns a response.
func HandleRPCRequest(req *RPCRequest) *RPCResponse {

	switch req.Method {

	// Required for VS Code MCP extension
	case "initialize":
		return HandleInitialize(req)

	// --------------------------
	// File Operation Handlers
	// --------------------------

	case ToolListFiles:
		files, err := fileops.ListFiles()
		if err != nil {
			return NewError(req.ID, -1, err.Error())
		}
		return NewResponse(req.ID, map[string]interface{}{
			"files": files,
		})

	case ToolReadFile:
		var p struct {
			File string `json:"file"`
		}
		json.Unmarshal(req.Params, &p)

		result, err := fileops.ReadFile(p.File)
		if err != nil {
			return NewError(req.ID, -1, err.Error())
		}
		return NewResponse(req.ID, result)

	case ToolWriteFile:
		var p struct {
			File    string `json:"file"`
			Content string `json:"content"`
		}
		json.Unmarshal(req.Params, &p)

		err := fileops.WriteFile(p.File, p.Content)
		if err != nil {
			return NewError(req.ID, -1, err.Error())
		}

		return NewResponse(req.ID, map[string]string{
			"status": "ok",
		})

	case ToolDeleteFile:
		var p struct {
			File string `json:"file"`
		}
		json.Unmarshal(req.Params, &p)

		err := fileops.DeleteFile(p.File)
		if err != nil {
			return NewError(req.ID, -1, err.Error())
		}

		return NewResponse(req.ID, map[string]string{
			"status": "deleted",
		})

	case ToolRenameFile:
		var p struct {
			Old string `json:"old"`
			New string `json:"new"`
		}
		json.Unmarshal(req.Params, &p)

		err := fileops.RenameFile(p.Old, p.New)
		if err != nil {
			return NewError(req.ID, -1, err.Error())
		}

		return NewResponse(req.ID, map[string]string{
			"status": "renamed",
		})

	case ToolCreateDir:
		var p struct {
			Name string `json:"name"`
		}
		json.Unmarshal(req.Params, &p)

		err := fileops.CreateDirectory(p.Name)
		if err != nil {
			return NewError(req.ID, -1, err.Error())
		}

		return NewResponse(req.ID, map[string]string{
			"status": "created",
		})

	case ToolSearchFiles:
		var p struct {
			Query string `json:"query"`
		}
		json.Unmarshal(req.Params, &p)

		results, err := fileops.SearchFiles(p.Query)
		if err != nil {
			return NewError(req.ID, -1, err.Error())
		}

		return NewResponse(req.ID, map[string]interface{}{
			"results": results,
		})
	}

	// Unknown method
	return NewError(req.ID, -32601, "Unknown method: "+req.Method)
}
