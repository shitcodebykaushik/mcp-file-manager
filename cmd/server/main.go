package main

import (
	"encoding/json"
	"fmt"
	"os"

	"mcp-file-manager/internal/mcp"
)

func sendCapabilities() {
	capabilities := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "notifications/capabilities",
		"params": map[string]interface{}{
			"version": "1.0",
			"capabilities": map[string]interface{}{
				"tools": mcp.GetToolList(),
			},
		},
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.Encode(capabilities)
}

func main() {

	// MUST SEND CAPABILITIES FIRST
	sendCapabilities()

	for {
		req, err := mcp.ReadRPCRequest(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, "read error:", err)
			return
		}

		resp := mcp.HandleRPCRequest(req)
		mcp.WriteRPCResponse(resp)
	}
}
