package policy

import core "github.com/mattyv/nas-search-mcp/generated/core/Core"

// HermesToken checks deployment configuration. Request credentials are still
// authenticated by the private HTTP handler.
func HermesToken(token, owner string) bool {
	return core.Companion_Default___.HermesToken(str(token), str(owner))
}

func HermesTool(name string) bool {
	return core.Companion_Default___.HermesTool(str(name))
}
