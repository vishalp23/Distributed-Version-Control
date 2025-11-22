package commands

import (
	"fmt"
)

func CreateBranch(name string, startPoint string) error {
	hash := startPoint

	// If startPoint is empty, use HEAD
	if hash == "" {
		headHash, err := GetHeadCommit()
		if err != nil {
			return fmt.Errorf("failed to get HEAD: %w", err)
		}
		if headHash == "" {
			return fmt.Errorf("HEAD points to nothing (no commits yet)")
		}
		hash = headHash
	}

	// Create the branch ref (e.g., refs/heads/feature-branch)
	ref := "refs/heads/" + name
	if err := UpdateRef(ref, hash); err != nil {
		return fmt.Errorf("failed to create branch %s: %w", name, err)
	}

	fmt.Printf("Created branch %s at %s\n", name, hash)
	return nil
}