package dbutil

import "strings"

// LikePrefix escapes query for a prefix LIKE (... ESCAPE '\').
// Callers (service) decide whether an empty query should search at all.
func LikePrefix(query string) string {
	query = strings.TrimSpace(query)
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(query)
	return escaped + "%"
}
