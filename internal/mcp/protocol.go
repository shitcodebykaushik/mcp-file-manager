package mcp

// This file defines ONLY the protocol-level helpers,
// keeping things clean and compatible with rpc.go + handler.go.

type CapabilitySpec struct {
	Tools []ToolSpec `json:"tools"`
}

type InitializeParams struct {
	Capabilities CapabilitySpec `json:"capabilities"`
}

type InitializeResult struct {
	Capabilities CapabilitySpec `json:"capabilities"`
}

// MCP expects us to reply to "initialize" even if we don't use it.
// VS Code and MCP Inspector may send initialize requests.
// We return a minimal valid response.

func HandleInitialize(req *RPCRequest) *RPCResponse {
	result := InitializeResult{
		Capabilities: CapabilitySpec{
			Tools: GetToolList(),
		},
	}

	return NewResponse(req.ID, result)
}
