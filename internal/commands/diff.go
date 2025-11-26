package commands

import (
	"fmt"
	"os"

	"github.com/vishalpatil/distributed-version-control/internal/diff"
	"github.com/vishalpatil/distributed-version-control/internal/index"
	"github.com/vishalpatil/distributed-version-control/internal/object"
)

func Diff() error {
	// 1. Read Index
	indexEntries, err := index.ReadIndex()
	if err != nil {
		return fmt.Errorf("failed to read index: %w", err)
	}

	for _, entry := range indexEntries {
		// 2. Read Working Directory Content
		newContentBytes, err := os.ReadFile(entry.Name)
		if os.IsNotExist(err) {
			// File deleted in workspace
			fmt.Printf("diff --git a/%s b/%s\n", entry.Name, entry.Name)
			fmt.Printf("deleted file mode %o\n", entry.Mode)
			continue
		}
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", entry.Name, err)
		}
		newContent := string(newContentBytes)

		// 3. Read Index Content (Blob)
		hash := fmt.Sprintf("%x", entry.Hash)
		_, oldContentBytes, err := object.ReadObject(hash)
		if err != nil {
			return fmt.Errorf("failed to read blob %s: %w", hash, err)
		}
		oldContent := string(oldContentBytes)

		// 4. Diff
		diffOutput := diff.Diff(entry.Name, oldContent, newContent)
		if diffOutput != "" {
			fmt.Println(diffOutput)
		}
	}

	return nil
}
