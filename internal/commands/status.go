package commands

import (
	"crypto/sha1"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/vishalpatil/distributed-version-control/internal/index"
	"github.com/vishalpatil/distributed-version-control/internal/object"
)

func Status() error {
	// 1. Read Index
	indexEntries, err := index.ReadIndex()
	if err != nil {
		return fmt.Errorf("failed to read index: %w", err)
	}
	indexMap := make(map[string]index.IndexEntry)
	for _, e := range indexEntries {
		indexMap[e.Name] = e
	}

	// 2. Read HEAD Tree
	headMap, err := getHeadTreeMap()
	if err != nil {
		return fmt.Errorf("failed to read HEAD tree: %w", err)
	}

	// 3. Scan Working Directory
	workDirFiles, err := scanWorkspace()
	if err != nil {
		return fmt.Errorf("failed to scan workspace: %w", err)
	}

	// --- Compare ---

	var staged []string
	var unstaged []string
	var untracked []string

	// Check for Staged changes (Index vs HEAD)
	for _, entry := range indexEntries {
		headHash, inHead := headMap[entry.Name]
		indexHash := fmt.Sprintf("%x", entry.Hash)

		if !inHead {
			staged = append(staged, "new file:   "+entry.Name)
		} else if headHash != indexHash {
			staged = append(staged, "modified:   "+entry.Name)
		}
	}
	// Note: We also need to check for deleted files in Index vs HEAD (staged deletion),
	// but vgit doesn't support 'git rm' yet, so we'll skip that for simplicity.

	// Check for Unstaged changes (WorkDir vs Index) and Untracked (WorkDir vs Index)
	for _, file := range workDirFiles {
		entry, inIndex := indexMap[file]

		if !inIndex {
			untracked = append(untracked, file)
		} else {
			// File is tracked. Check if modified.
			// We calculate hash of the file on disk.
			content, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			// Calculate Blob Hash
			header := fmt.Sprintf("blob %d\000", len(content))
			store := append([]byte(header), content...)
			fileHashBytes := sha1.Sum(store)
			fileHash := fmt.Sprintf("%x", fileHashBytes)

			indexHash := fmt.Sprintf("%x", entry.Hash)

			if fileHash != indexHash {
				unstaged = append(unstaged, "modified:   "+file)
			}
		}
	}

	// Print Results
	if len(staged) > 0 {
		fmt.Println("Changes to be committed:")
		for _, s := range staged {
			fmt.Printf("\t%s\n", s)
		}
		fmt.Println()
	}

	if len(unstaged) > 0 {
		fmt.Println("Changes not staged for commit:")
		for _, s := range unstaged {
			fmt.Printf("\t%s\n", s)
		}
		fmt.Println()
	}

	if len(untracked) > 0 {
		fmt.Println("Untracked files:")
		for _, s := range untracked {
			fmt.Printf("\t%s\n", s)
		}
		fmt.Println()
	}

	if len(staged) == 0 && len(unstaged) == 0 && len(untracked) == 0 {
		fmt.Println("nothing to commit, working tree clean")
	}

	return nil
}

// Helper to get map of path -> hash for HEAD
func getHeadTreeMap() (map[string]string, error) {
	result := make(map[string]string)

	headHash, err := GetHeadCommit()
	if err != nil {
		return nil, err
	}
	if headHash == "" {
		return result, nil // Empty repo
	}

	// Read Commit Object to get Tree Hash
	_, content, err := object.ReadObject(headHash)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(content), "\n")
	treeLine := lines[0] // "tree <hash>"
	if !strings.HasPrefix(treeLine, "tree ") {
		return nil, fmt.Errorf("invalid commit format")
	}
	rootTreeHash := strings.TrimPrefix(treeLine, "tree ")

	// Recursively read tree
	err = readTreeRecursive(rootTreeHash, "", result)
	return result, err
}

func readTreeRecursive(treeHash string, prefix string, result map[string]string) error {
	entries, err := object.ReadTree(treeHash)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		path := filepath.Join(prefix, entry.Name)
		if entry.Mode == "40000" { // Directory
			if err := readTreeRecursive(entry.Hash, path, result); err != nil {
				return err
			}
		} else { // Blob
			result[path] = entry.Hash
		}
	}
	return nil
}

// Scan workspace for files (ignoring .git)
func scanWorkspace() ([]string, error) {
	var files []string
	err := filepath.Walk(".", func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if path == "." {
			return nil
		}
		if info.IsDir() {
			if path == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		files = append(files, path)
		return nil
	})
	return files, err
}
