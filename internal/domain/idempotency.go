package domain

import "strings"

func IdempotencyScope(workspaceID, actorID, operation, key string) string {
	return strings.TrimSpace(key)
}
