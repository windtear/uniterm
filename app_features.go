package main

import "github.com/ys-ll/uniterm/backend/serverpolicy"

// appFeatureFlags reports the enabled server-policy groups as a plain
// string map for the frontend feature store. The desktop policy is
// AllowAll, so every group reports enabled; the server build reports only
// the groups the operator enabled.
func appFeatureFlags() map[string]bool {
	policy := currentServerPolicy()
	flags := make(map[string]bool, len(serverpolicy.Groups))
	for _, group := range serverpolicy.Groups {
		flags[string(group)] = policy.Enabled(group)
	}
	return flags
}
