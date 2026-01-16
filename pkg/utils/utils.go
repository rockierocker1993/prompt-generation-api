package utils

import (
	"strings"
)

// Sanitize removes unwanted characters from input
func Sanitize(input string) string {
	return strings.TrimSpace(input)
}

// Truncate limits string length
func Truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
