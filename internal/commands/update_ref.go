package commands

import (
	"fmt"
	"os"
	"path/filepath"
)

func UpdateRef(ref string, hash string) error {
	refPath := filepath.Join(".git", ref)

	// Ensure the directory exists (e.g., .git/refs/heads)
	if err := os.MkdirAll(filepath.Dir(refPath), 0755); err != nil {
		return fmt.Errorf("failed to create ref directory: %w", err)
	}

	// Write the hash to the ref file
	// We add a newline because Git refs usually end with one
	if err := os.WriteFile(refPath, []byte(hash+"\n"), 0644); err != nil {
		return fmt.Errorf("failed to write ref: %w", err)
	}

	return nil
}
