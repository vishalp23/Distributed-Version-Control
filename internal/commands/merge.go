package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/vishalpatil/distributed-version-control/internal/object"
)

func Merge(branchName string) error {
	// 1. Get current HEAD
	currentHash, err := GetHeadCommit()
	if err != nil {
		return err
	}
	if currentHash == "" {
		return fmt.Errorf("HEAD is empty (no commits yet)")
	}

	// 2. Get target branch hash
	targetHash, err := resolveRef(branchName)
	if err != nil {
		return err
	}
	if targetHash == "" {
		return fmt.Errorf("branch '%s' not found", branchName)
	}

	// 3. Check if already up-to-date
	if currentHash == targetHash {
		fmt.Println("Already up-to-date.")
		return nil
	}

	// 4. Check if fast-forward is possible
	// Target must be a descendant of current
	if isAncestor(currentHash, targetHash) {
		// Fast-forward
		fmt.Printf("Fast-forwarding to %s...\n", targetHash[:7])
		if err := UpdateHead(targetHash); err != nil {
			return err
		}
		// Checkout to update working directory
		if err := Checkout(branchName); err != nil {
			return fmt.Errorf("failed to update working directory: %w", err)
		}
		fmt.Println("Merge successful (fast-forward).")
		return nil
	}

	// 5. Check if target is ancestor of current (already merged)
	if isAncestor(targetHash, currentHash) {
		fmt.Println("Already up-to-date.")
		return nil
	}

	// 6. Three-way merge needed
	return fmt.Errorf("divergent branches detected; three-way merge not yet implemented")
}

// resolveRef resolves a branch name to a commit hash
// Checks: refs/heads/<name>, refs/remotes/origin/<name>
func resolveRef(name string) (string, error) {
	// Try local branch
	hash, err := readRef("refs/heads/" + name)
	if err == nil && hash != "" {
		return hash, nil
	}

	// Try remote branch
	hash, err = readRef("refs/remotes/origin/" + name)
	if err == nil && hash != "" {
		return hash, nil
	}

	// Try as direct hash
	if len(name) >= 7 {
		return name, nil
	}

	return "", fmt.Errorf("ref not found: %s", name)
}

// isAncestor checks if 'ancestor' is an ancestor of 'descendant'
// by traversing the commit graph backwards from descendant
func isAncestor(ancestor, descendant string) bool {
	visited := make(map[string]bool)
	queue := []string{descendant}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if visited[current] {
			continue
		}
		visited[current] = true

		if current == ancestor {
			return true
		}

		// Get parent commits
		parents, err := getParents(current)
		if err != nil {
			continue
		}
		queue = append(queue, parents...)
	}

	return false
}

// getParents returns the parent commit hashes for a given commit
func getParents(commitHash string) ([]string, error) {
	objType, content, err := object.ReadObject(commitHash)
	if err != nil {
		return nil, err
	}
	if objType != "commit" {
		return nil, fmt.Errorf("not a commit: %s", commitHash)
	}

	var parents []string
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "parent ") {
			parent := strings.TrimPrefix(line, "parent ")
			parents = append(parents, parent)
		}
	}

	return parents, nil
}

// readRef reads a ref file and returns the commit hash
func readRef(refPath string) (string, error) {
	fullPath := filepath.Join(".git", refPath)
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(content)), nil
}
