package commands

import (
	"fmt"
)

func Commit(message string) error {
	// 1. Create the tree from the INDEX (not directory)
	treeHash, err := WriteTreeFromIndex()
	if err != nil {
		return fmt.Errorf("failed to write tree: %w", err)
	}

	// 2. Get the parent commit from HEAD
	parentHash, err := GetHeadCommit()
	if err != nil {
		return fmt.Errorf("failed to get parent commit: %w", err)
	}

	// 3. Create the commit object
	commitHash, err := CommitTree(treeHash, parentHash, message)
	if err != nil {
		return fmt.Errorf("failed to create commit: %w", err)
	}

	// 4. Update HEAD to point to the new commit
	if err := UpdateHead(commitHash); err != nil {
		return fmt.Errorf("failed to update HEAD: %w", err)
	}

	fmt.Printf("[%s] %s\n", commitHash[:7], message)
	return nil
}
