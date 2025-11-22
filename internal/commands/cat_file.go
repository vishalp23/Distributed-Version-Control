package commands

import (
	"fmt"

	"github.com/vishalpatil/distributed-version-control/internal/object"
)

func CatFile(hash string) error {
	objType, content, err := object.ReadObject(hash)
	if err != nil {
		return err
	}

	// For now, we just print the content. In real git -p pretty prints based on type.
	// But for blobs, it's just the content.
	if objType == "blob" {
		fmt.Print(string(content))
	} else {
		fmt.Printf("Type: %s\nContent:\n%s\n", objType, string(content))
	}

	return nil
}
