package utils

import (
	"fmt"
	"os"
	"runtime"
)

// GetTempPath returns cross-platform temporary path
func GetTempPath(filename string) string {
	var tempDir string
	if runtime.GOOS == "windows" {
		tempDir = "./tmp" // Use local tmp for development
	} else {
		tempDir = "/tmp"  // Use /tmp for Linux/Cloud
	}

	// Ensure the directory exists
	_ = os.MkdirAll(tempDir, os.ModePerm)

	return fmt.Sprintf("%s/%s", tempDir, filename)
}
