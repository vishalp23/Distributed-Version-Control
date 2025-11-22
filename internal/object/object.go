package object

import (
	"compress/zlib"
	"crypto/sha1"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func WriteObject(content []byte, format string) (string, error) {
	header := fmt.Sprintf("%s %d\000", format, len(content))
	store := append([]byte(header), content...)

	hash := sha1.Sum(store)
	hashString := fmt.Sprintf("%x", hash)

	objectPath := filepath.Join(".git", "objects", hashString[:2], hashString[2:])
	if _, err := os.Stat(objectPath); err == nil {
		return hashString, nil // Object already exists
	}

	if err := os.MkdirAll(filepath.Dir(objectPath), 0755); err != nil {
		return "", fmt.Errorf("failed to create object directory: %w", err)
	}

	file, err := os.Create(objectPath)
	if err != nil {
		return "", fmt.Errorf("failed to create object file: %w", err)
	}
	defer file.Close()

	writer := zlib.NewWriter(file)
	if _, err := writer.Write(store); err != nil {
		return "", fmt.Errorf("failed to write compressed data: %w", err)
	}
	writer.Close()

	return hashString, nil
}

func ReadObject(hash string) (string, []byte, error) {
	objectPath := filepath.Join(".git", "objects", hash[:2], hash[2:])
	file, err := os.Open(objectPath)
	if err != nil {
		return "", nil, fmt.Errorf("failed to open object file: %w", err)
	}
	defer file.Close()

	reader, err := zlib.NewReader(file)
	if err != nil {
		return "", nil, fmt.Errorf("failed to create zlib reader: %w", err)
	}
	defer reader.Close()

	content, err := io.ReadAll(reader)
	if err != nil {
		return "", nil, fmt.Errorf("failed to read object content: %w", err)
	}

	// Parse header
	// Header format: "type size\0content"
	var typeEnd int
	for i, b := range content {
		if b == ' ' {
			typeEnd = i
			break
		}
	}
	if typeEnd == 0 {
		return "", nil, fmt.Errorf("invalid object header")
	}
	objType := string(content[:typeEnd])

	var nullByte int
	for i, b := range content {
		if b == 0 {
			nullByte = i
			break
		}
	}
	if nullByte == 0 {
		return "", nil, fmt.Errorf("invalid object header")
	}

	return objType, content[nullByte+1:], nil
}

type TreeEntry struct {
	Mode string
	Name string
	Hash string
}

func WriteTreeObject(entries []TreeEntry) (string, error) {
	var content []byte
	for _, entry := range entries {
		// Format: "mode name\0sha1_bytes"
		// Note: sha1 must be binary, not hex string
		hashBytes := make([]byte, 20)
		// Convert hex hash to binary
		for i := 0; i < 20; i++ {
			var val byte
			fmt.Sscanf(entry.Hash[i*2:i*2+2], "%x", &val)
			hashBytes[i] = val
		}

		entryBytes := []byte(fmt.Sprintf("%s %s\000", entry.Mode, entry.Name))
		entryBytes = append(entryBytes, hashBytes...)
		content = append(content, entryBytes...)
	}

	return WriteObject(content, "tree")
}
