package commands

import (
	"fmt"
	"time"

	"github.com/vishalpatil/distributed-version-control/internal/config"
	"github.com/vishalpatil/distributed-version-control/internal/object"
)

func CommitTree(treeHash string, parentHash string, message string) (string, error) {
	timestamp := time.Now().Unix()
	timezone := "+0000" // Simplified

	cfg := config.GetConfig()
	author := fmt.Sprintf("%s <%s> %d %s", cfg.AuthorName, cfg.AuthorEmail, timestamp, timezone)

	content := fmt.Sprintf("tree %s\n", treeHash)
	if parentHash != "" {
		content += fmt.Sprintf("parent %s\n", parentHash)
	}
	content += fmt.Sprintf("author %s\n", author)
	content += fmt.Sprintf("committer %s\n", author)
	content += fmt.Sprintf("\n%s\n", message)

	return object.WriteObject([]byte(content), "commit")
}
