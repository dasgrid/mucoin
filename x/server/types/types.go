package types

import "strings"

// NormalizeServerName returns the canonical representation used by the
// server-name index.
func NormalizeServerName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
