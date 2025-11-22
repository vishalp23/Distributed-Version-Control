package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// GetHeadCommit resolves HEAD to a commit hash.
// Returns "" if HEAD exists but points to nothing (e.g. fresh repo), or error if something breaks.
func GetHeadCommit() (string, error) {
	headPath := filepath.Join(".git", "HEAD")
	if _, err := os.Stat(headPath); os.IsNotExist(err) {
		return "", nil // No HEAD yet (fresh repo)
	}

	content, err := os.ReadFile(headPath)
	if err != nil {
		return "", fmt.Errorf("failed to read HEAD: %w", err)
	}

	ref := strings.TrimSpace(string(content))

	// If HEAD is a reference (e.g., "ref: refs/heads/master")
	if strings.HasPrefix(ref, "ref: ") {
		refPath := strings.TrimPrefix(ref, "ref: ")
		fullRefPath := filepath.Join(".git", refPath)

		if _, err := os.Stat(fullRefPath); os.IsNotExist(err) {
			return "", nil // Branch file doesn't exist yet (fresh branch)
		}

		hashBytes, err := os.ReadFile(fullRefPath)
		if err != nil {
			return "", fmt.Errorf("failed to read ref %s: %w", refPath, err)
		}
		return strings.TrimSpace(string(hashBytes)), nil
	}

	// Detached HEAD (just a hash)
	return ref, nil
}

// UpdateHead updates the reference pointed to by HEAD (or HEAD itself) to the new hash.
func UpdateHead(hash string) error {
	headPath := filepath.Join(".git", "HEAD")
	content, err := os.ReadFile(headPath)
	if err != nil {
		// If HEAD doesn't exist, assume we are on master
		if os.IsNotExist(err) {
			if err := os.WriteFile(headPath, []byte("ref: refs/heads/master\n"), 0644); err != nil {
				return err
			}
			content = []byte("ref: refs/heads/master\n")
		} else {
			return err
		}
	}

	ref := strings.TrimSpace(string(content))

	if strings.HasPrefix(ref, "ref: ") {
		refName := strings.TrimPrefix(ref, "ref: ")
		return UpdateRef(refName, hash)
	}

	// Detached HEAD
	return os.WriteFile(headPath, []byte(hash+"\n"), 0644)
}
