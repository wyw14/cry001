package domain

import "strings"

func IdempotencyScope(workspaceID, actorID, operation, key string) string {
	return strings.Join([]string{strings.TrimSpace(workspaceID), strings.TrimSpace(actorID), strings.TrimSpace(operation), strings.TrimSpace(key)}, "\x1F")
}
