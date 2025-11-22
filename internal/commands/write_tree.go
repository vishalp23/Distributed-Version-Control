package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/vishalpatil/distributed-version-control/internal/index"
	"github.com/vishalpatil/distributed-version-control/internal/object"
)

func WriteTree(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("failed to read directory %s: %w", dir, err)
	}

	var treeEntries []object.TreeEntry
	for _, entry := range entries {
		if entry.Name() == ".git" {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		var hash string
		var mode string

		if entry.IsDir() {
			hash, err = WriteTree(path)
			if err != nil {
				return "", err
			}
			mode = "40000" // Directory
		} else {
			content, err := os.ReadFile(path)
			if err != nil {
				return "", fmt.Errorf("failed to read file %s: %w", path, err)
			}
			hash, err = object.WriteObject(content, "blob")
			if err != nil {
				return "", err
			}
			mode = "100644" // Regular file
		}

		treeEntries = append(treeEntries, object.TreeEntry{
			Mode: mode,
			Name: entry.Name(),
			Hash: hash,
		})
	}

	// Sort entries by name (Git requirement)
	sort.Slice(treeEntries, func(i, j int) bool {
		return treeEntries[i].Name < treeEntries[j].Name
	})

	return object.WriteTreeObject(treeEntries)
}

func WriteTreeFromIndex() (string, error) {
	entries, err := index.ReadIndex()
	if err != nil {
		return "", fmt.Errorf("failed to read index: %w", err)
	}
	return buildTree(entries, "")
}

func buildTree(entries []index.IndexEntry, prefix string) (string, error) {
	var treeEntries []object.TreeEntry

	// Group entries by the next path component relative to prefix
	// key: name of the component (file or dir name)
	// value: list of entries inside that component
	groups := make(map[string][]index.IndexEntry)

	for _, entry := range entries {
		// Remove prefix from path
		relPath := strings.TrimPrefix(entry.Name, prefix)
		if relPath == entry.Name && prefix != "" {
			// Should not happen if logic is correct
			continue
		}

		parts := strings.SplitN(relPath, "/", 2)
		component := parts[0]
		groups[component] = append(groups[component], entry)
	}

	// Sort components for consistent tree order
	var components []string
	for c := range groups {
		components = append(components, c)
	}
	sort.Strings(components)

	for _, component := range components {
		groupEntries := groups[component]

		// Check if it's a file (only 1 entry and name matches exactly)
		// Note: This logic assumes no file has the same name as a directory at the same level
		if len(groupEntries) == 1 && groupEntries[0].Name == prefix+component {
			entry := groupEntries[0]
			hashString := fmt.Sprintf("%x", entry.Hash)
			treeEntries = append(treeEntries, object.TreeEntry{
				Mode: fmt.Sprintf("%o", entry.Mode), // Convert uint32 mode to octal string
				Name: component,
				Hash: hashString,
			})
		} else {
			// It's a directory
			subHash, err := buildTree(groupEntries, prefix+component+"/")
			if err != nil {
				return "", err
			}
			treeEntries = append(treeEntries, object.TreeEntry{
				Mode: "40000",
				Name: component,
				Hash: subHash,
			})
		}
	}

	return object.WriteTreeObject(treeEntries)
}
