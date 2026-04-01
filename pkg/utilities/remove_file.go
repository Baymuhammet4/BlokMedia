package utilities

import (
	"fmt"
	"os"
	"path/filepath"
)

// RemoveFiles safely removes image files from the given folder.
// It skips empty or directory inputs and logs any issues cleanly.
func RemoveFiles(files ...string) error {
	rootPath := filepath.Join(".", "uploads")
	var allErr error

	for _, file := range files {
		// Skip empty file names to prevent accidental directory removal.
		if file == "" {
			fmt.Println("warning: empty filename passed to RemoveFiles, skipping")
			continue
		}

		fullPath := filepath.Join(rootPath, file)

		// Stat the file to make sure it exists and is a regular file.
		info, err := os.Stat(fullPath)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Printf("warning: file does not exist: %s\n", fullPath)
			} else {
				fmt.Printf("error accessing file: %s: %v\n", fullPath, err)
				allErr = fmt.Errorf("%w; %v", allErr, err)
			}
			continue
		}

		// Make sure it's not a directory.
		if info.IsDir() {
			fmt.Printf("warning: skipping directory instead of file: %s\n", fullPath)
			continue
		}

		// Try to delete the file.
		if err := os.Remove(fullPath); err != nil {
			fmt.Printf("error removing file: %s: %v\n", fullPath, err)
			allErr = fmt.Errorf("%w; %v", allErr, err)
			continue
		}
	}

	return allErr
}
