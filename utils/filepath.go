package utils

import (
	"path/filepath"
	"strings"
)

func RootDir(path string) string {
	cleaned := filepath.Clean(path)
	parts := strings.Split(cleaned, string(filepath.Separator))
	if len(parts) == 0 {
		return ""
	}
	// If path is absolute and starts with separator, the first element might be empty
	for _, part := range parts {
		if part != "" {
			return part
		}
	}
	return ""
}
