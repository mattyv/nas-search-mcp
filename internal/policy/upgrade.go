package policy

import core "github.com/mattyv/nas-search-mcp/generated/core/Core"

func CanPrepareUpgrade(browserAvailable, oauth, bearer bool) bool {
	return core.Companion_Default___.CanPrepareUpgrade(browserAvailable, oauth, bearer)
}
