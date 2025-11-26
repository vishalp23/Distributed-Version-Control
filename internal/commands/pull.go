package commands

import (
	"fmt"
)

// Pull fetches from remote and merges into current branch
func Pull(remote, branch string) error {
	if remote == "" {
		remote = "origin"
	}

	// 1. Fetch
	fmt.Printf("Fetching from %s...\n", remote)
	if err := Fetch(remote); err != nil {
		return err
	}

	// 2. Merge
	// If branch is specified, merge that branch
	// Otherwise, merge the tracking branch (remote/current-branch)
	if branch == "" {
		// Get current branch name
		headContent, err := readRef("HEAD")
		if err != nil {
			return err
		}
		// HEAD format: ref: refs/heads/main
		if len(headContent) > 16 && headContent[:16] == "ref: refs/heads/" {
			branch = headContent[16:]
		} else {
			return fmt.Errorf("not on a branch (detached HEAD)")
		}
	}

	// Merge remote/<branch>
	remoteBranch := fmt.Sprintf("%s/%s", remote, branch)
	fmt.Printf("Merging %s...\n", remoteBranch)
	if err := Merge(remoteBranch); err != nil {
		return err
	}

	return nil
}
