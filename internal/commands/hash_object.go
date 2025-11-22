package commands

import (
	"fmt"
	"os"

	"github.com/vishalpatil/distributed-version-control/internal/object"
)

func HashObject(file string, write bool) error {
	content, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", file, err)
	}

	hash, err := object.WriteObject(content, "blob")
	if err != nil {
		return err
	}

	fmt.Println(hash)
	return nil
}
