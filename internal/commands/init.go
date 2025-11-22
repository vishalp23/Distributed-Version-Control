package commands

import (
	"fmt"
	"os"
	"path/filepath"
)

func Init(dir string) error {
	for _, d := range []string{".git", ".git/objects", ".git/refs"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", d, err)
		}
	}

	headFile := filepath.Join(dir, ".git/HEAD")
	headContent := []byte("ref: refs/heads/master\n")
	if err := os.WriteFile(headFile, headContent, 0644); err != nil {
		return fmt.Errorf("failed to write HEAD file: %w", err)
	}

	fmt.Println("Initialized empty Git repository in " + filepath.Join(dir, ".git"))
	return nil
}
