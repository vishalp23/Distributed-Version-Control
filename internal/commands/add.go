package commands

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/vishalpatil/distributed-version-control/internal/index"
	"github.com/vishalpatil/distributed-version-control/internal/object"
)

func Add(args []string) error {
	// Expand directories to files
	var files []string
	for _, arg := range args {
		info, err := os.Stat(arg)
		if err != nil {
			return fmt.Errorf("failed to stat %s: %w", arg, err)
		}

		if info.IsDir() {
			err := filepath.Walk(arg, func(path string, info fs.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if !info.IsDir() {
					// Skip .git directory
					if strings.Contains(path, ".git/") || strings.HasPrefix(path, ".git") {
						return nil
					}
					files = append(files, path)
				}
				return nil
			})
			if err != nil {
				return fmt.Errorf("failed to walk dir %s: %w", arg, err)
			}
		} else {
			files = append(files, arg)
		}
	}

	// Read existing index
	entries, err := index.ReadIndex()
	if err != nil {
		// If error (e.g. format mismatch), maybe start fresh?
		// For now, just return error
		return fmt.Errorf("failed to read index: %w", err)
	}

	// Create a map for easy lookup/update
	entryMap := make(map[string]index.IndexEntry)
	for _, e := range entries {
		entryMap[e.Name] = e
	}

	for _, file := range files {
		// 1. Hash the file (create blob)
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", file, err)
		}

		hashString, err := object.WriteObject(content, "blob")
		if err != nil {
			return err
		}

		// Convert hex hash to [20]byte
		var hash [20]byte
		for i := 0; i < 20; i++ {
			var val byte
			fmt.Sscanf(hashString[i*2:i*2+2], "%x", &val)
			hash[i] = val
		}

		// 2. Get file stats
		info, err := os.Stat(file)
		if err != nil {
			return err
		}
		stat := info.Sys().(*syscall.Stat_t)

		// 3. Create Index Entry
		entry := index.IndexEntry{
			CtimeSec:  uint32(stat.Ctimespec.Sec),
			CtimeNano: uint32(stat.Ctimespec.Nsec),
			MtimeSec:  uint32(stat.Mtimespec.Sec),
			MtimeNano: uint32(stat.Mtimespec.Nsec),
			Dev:       uint32(stat.Dev),
			Ino:       uint32(stat.Ino),
			Mode:      uint32(stat.Mode),
			Uid:       uint32(stat.Uid),
			Gid:       uint32(stat.Gid),
			Size:      uint32(stat.Size),
			Hash:      hash,
			Flags:     uint16(len(file)), // Simplified flags (just name length)
			Name:      file,
		}

		entryMap[file] = entry
		fmt.Printf("Added %s\n", file)
	}

	// Convert map back to slice
	newEntries := make([]index.IndexEntry, 0, len(entryMap))
	for _, e := range entryMap {
		newEntries = append(newEntries, e)
	}

	// 4. Write index
	return index.WriteIndex(newEntries)
}
