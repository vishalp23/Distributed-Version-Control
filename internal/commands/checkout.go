package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/vishalpatil/distributed-version-control/internal/object"
)

func Checkout(arg string) error {
	// Check if arg is a branch name
	branchRef := "refs/heads/" + arg
	branchPath := filepath.Join(".git", branchRef)

	var commitHash string
	isBranch := false

	if _, err := os.Stat(branchPath); err == nil {
		// It's a branch!
		content, err := os.ReadFile(branchPath)
		if err != nil {
			return fmt.Errorf("failed to read branch ref: %w", err)
		}
		commitHash = strings.TrimSpace(string(content))
		isBranch = true
	} else {
		// Assume it's a commit hash
		commitHash = arg
	}

	// 1. Get the tree hash from the commit
	objType, content, err := object.ReadObject(commitHash)
	if err != nil {
		return err
	}

	if objType != "commit" {
		return fmt.Errorf("object %s is not a commit", commitHash)
	}

	lines := strings.Split(string(content), "\n")
	treeHash := ""
	for _, line := range lines {
		if strings.HasPrefix(line, "tree ") {
			treeHash = strings.TrimPrefix(line, "tree ")
			break
		}
	}

	if treeHash == "" {
		return fmt.Errorf("commit %s has no tree", commitHash)
	}

	// 2. Restore the tree to the current directory
	// WARNING: This overwrites files!
	if err := restoreTree(treeHash, "."); err != nil {
		return err
	}

	// 3. Update HEAD
	if isBranch {
		// Point HEAD to the branch ref (e.g., "ref: refs/heads/master")
		headPath := filepath.Join(".git", "HEAD")
		if err := os.WriteFile(headPath, []byte("ref: "+branchRef+"\n"), 0644); err != nil {
			return fmt.Errorf("failed to update HEAD: %w", err)
		}
		fmt.Printf("Switched to branch '%s'\n", arg)
	} else {
		// Detached HEAD
		if err := UpdateHead(commitHash); err != nil {
			return fmt.Errorf("failed to update HEAD: %w", err)
		}
		fmt.Printf("Switched to commit %s\n", commitHash)
	}

	return nil
}

func restoreTree(treeHash string, dirPath string) error {
	entries, err := object.ReadTree(treeHash)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		path := filepath.Join(dirPath, entry.Name)

		if entry.Mode == "40000" { // Directory
			if err := os.MkdirAll(path, 0755); err != nil {
				return fmt.Errorf("failed to create directory %s: %w", path, err)
			}
			if err := restoreTree(entry.Hash, path); err != nil {
				return err
			}
		} else { // Blob
			_, content, err := object.ReadObject(entry.Hash)
			if err != nil {
				return err
			}

			// TODO: Handle executable permissions (100755)
			if err := os.WriteFile(path, content, 0644); err != nil {
				return fmt.Errorf("failed to write file %s: %w", path, err)
			}
		}
	}
	return nil
}
