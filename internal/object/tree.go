package object

import (
	"fmt"
)

func ReadTree(hash string) ([]TreeEntry, error) {
	objType, content, err := ReadObject(hash)
	if err != nil {
		return nil, err
	}

	if objType != "tree" {
		return nil, fmt.Errorf("object %s is not a tree", hash)
	}

	var entries []TreeEntry
	i := 0
	for i < len(content) {
		// Parse mode
		modeEnd := -1
		for j := i; j < len(content); j++ {
			if content[j] == ' ' {
				modeEnd = j
				break
			}
		}
		if modeEnd == -1 {
			break
		}
		mode := string(content[i:modeEnd])
		i = modeEnd + 1

		// Parse name
		nameEnd := -1
		for j := i; j < len(content); j++ {
			if content[j] == 0 {
				nameEnd = j
				break
			}
		}
		if nameEnd == -1 {
			break
		}
		name := string(content[i:nameEnd])
		i = nameEnd + 1

		// Parse hash (20 bytes)
		if i+20 > len(content) {
			break
		}
		hashBytes := content[i : i+20]
		hash := fmt.Sprintf("%x", hashBytes)
		i += 20

		entries = append(entries, TreeEntry{
			Mode: mode,
			Name: name,
			Hash: hash,
		})
	}

	return entries, nil
}
