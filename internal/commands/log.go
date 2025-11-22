package commands

import (
	"fmt"
	"strings"

	"github.com/vishalpatil/distributed-version-control/internal/object"
)

func Log(commitHash string) error {
	// Resolve HEAD
	if commitHash == "HEAD" {
		var err error
		commitHash, err = GetHeadCommit()
		if err != nil {
			return fmt.Errorf("failed to resolve HEAD: %w", err)
		}
	}

	// Resolve branch names (simple check)
	// If it's not a hash (40 chars hex), assume it's a branch
	if len(commitHash) != 40 {
		// Try to read refs/heads/<name>
		// This is a quick hack. Ideally we'd have a generic ResolveRef.
		// But for now, let's just check if it's a branch.
		// Actually, let's just rely on the fact that if it's not a hash, it might be a ref.
		// But wait, GetHeadCommit only handles HEAD.
		// Let's just handle HEAD for now as requested by the user.
	}

	for commitHash != "" {
		objType, content, err := object.ReadObject(commitHash)
		if err != nil {
			return err
		}

		if objType != "commit" {
			return fmt.Errorf("object %s is not a commit", commitHash)
		}

		lines := strings.Split(string(content), "\n")
		parentHash := ""
		author := ""
		message := ""
		inMessage := false

		fmt.Printf("commit %s\n", commitHash)

		for _, line := range lines {
			if inMessage {
				message += line + "\n"
				continue
			}

			if line == "" {
				inMessage = true
				continue
			}

			parts := strings.SplitN(line, " ", 2)
			if len(parts) < 2 {
				continue
			}

			switch parts[0] {
			case "parent":
				parentHash = parts[1]
			case "author":
				author = parts[1]
				fmt.Printf("Author: %s\n", author)
			}
		}

		// Print message (trim extra newline at the end)
		fmt.Printf("\n    %s\n", strings.TrimSpace(message))

		commitHash = parentHash
	}

	return nil
}
