package domain

import "strings"

// Split "<left>/<right>" on the first slash. With no slash, left is empty
// and right is the whole id.
func SplitId(id string) (string, string) {
	parts := strings.SplitN(id, "/", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return "", id
}
