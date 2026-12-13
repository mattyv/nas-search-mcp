package main

import (
	"log"
	"net/http"
	"os"

	"github.com/mattyv/nas-search-mcp/internal/app"
	"github.com/mattyv/nas-search-mcp/internal/policy"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The SDK has no public server tool iterator. Share typed registrations rather
// than proxying incoming JSON-RPC messages to the owner's server.
type toolTarget struct {
	server *mcp.Server
	hermes bool
}

func addSharedTool[In, Out any](target toolTarget, tool *mcp.Tool, handler mcp.ToolHandlerFor[In, Out]) {
	if target.hermes {
		if !policy.HermesTool(tool.Name) {
			return
		}
		tool.Annotations = &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: boolPointer(false)}
	}
	mcp.AddTool(target.server, tool, handler)
}

// Called only by the private listener. No owner sessions, OAuth tokens or
// optional device controls are available through this separate MCP server.
func registerHermes(mux *http.ServeMux, ownerToken string, a *app.App, mem *memorySetup) {
	token := os.Getenv("NAS_HERMES_TOKEN")
	if token == "" {
		return
	}
	if !policy.HermesToken(token, ownerToken) {
		log.Print("Hermes disabled: NAS_HERMES_TOKEN must contain at least 32 characters and differ from NAS_TOKEN")
		return
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "nas-search-hermes", Version: "0.1.0"}, nil)
	target := toolTarget{server: server, hermes: true}
	registerFileTools(target, a)
	if mem != nil {
		registerHunchTools(target, mem.client, mem.roots, mem.defaultScope)
	}
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	mux.Handle("/hermes/mcp", app.Protect(token, handler))
}
