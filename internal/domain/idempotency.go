package domain

import "strings"

func IdempotencyScope(siteID, actorID, operation, key string) string {
	return strings.TrimSpace(key)
}
