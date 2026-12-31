package main

import (
	"github.com/mattyv/nas-search-mcp/internal/oauth"
	"github.com/mattyv/nas-search-mcp/internal/routinemcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Only the OAuth listener can attach fresh planner consent to a request.
func addClockPlanner(server *mcp.Server, socket string) {
	if socket != "" {
		routinemcp.RegisterRemotePlanner(server, socket, oauth.ClockPlannerAllowed)
		routinemcp.RegisterRemoteTimers(server, socket, oauth.ClockTimersAllowed)
	}
}
