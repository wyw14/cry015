package domain

import "strings"

func IdempotencyScope(siteID, actorID, operation, key string) string {
	parts := []string{siteID, actorID, operation, key}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ":")
}
