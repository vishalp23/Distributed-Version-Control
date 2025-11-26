package packfile

import (
	"compress/zlib"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"io"
	"strings"

	"github.com/vishalpatil/distributed-version-control/internal/object"
)

// ObjectToPack represents an object to be written to the packfile.
type ObjectToPack struct {
	Hash string
	Type string // "commit", "tree", "blob"
	Data []byte
}

// CollectObjects traverses the commit graph and returns all reachable objects.
// For simplicity, it collects EVERYTHING reachable from the commit.
// In a real push, we would stop at objects the server already has (using "have" refs).
func CollectObjects(commitHash string) ([]ObjectToPack, error) {
	visited := make(map[string]bool)
	var objects []ObjectToPack

	// Helper function for recursion
	var traverse func(hash string) error
	traverse = func(hash string) error {
		if visited[hash] {
			return nil
		}
		visited[hash] = true

		objType, content, err := object.ReadObject(hash)
		if err != nil {
			return err
		}

		// Add to list
		objects = append(objects, ObjectToPack{
			Hash: hash,
			Type: objType,
			Data: content,
		})

		// Recurse based on type
		switch objType {
case "commit":
			// Parse commit to find tree and parents
			lines := strings.Split(string(content), "\n")
			for _, line := range lines {
				if strings.HasPrefix(line, "tree ") {
					treeHash := strings.TrimPrefix(line, "tree ")
					if err := traverse(treeHash); err != nil {
						return err
					}
				} else if strings.HasPrefix(line, "parent ") {
					parentHash := strings.TrimPrefix(line, "parent ")
					if err := traverse(parentHash); err != nil {
						return err
					}
				}
			}
		case "tree":
			// Parse tree to find subtrees and blobs
			entries, err := object.ReadTree(hash)
			if err != nil {
				return err
			}
			for _, entry := range entries {
				if err := traverse(entry.Hash); err != nil {
					return err
				}
			}
		}

		return nil
	}

	if err := traverse(commitHash); err != nil {
		return nil, err
	}

	return objects, nil
}

// WritePackfile writes the objects to the writer in Git Packfile format.
func WritePackfile(w io.Writer, objects []ObjectToPack) error {
	// Calculate SHA-1 of the packfile as we write
	hasher := sha1.New()
	mw := io.MultiWriter(w, hasher)

	// 1. Header
	// Signature: "PACK"
	if _, err := mw.Write([]byte("PACK")); err != nil {
		return err
	}
	// Version: 2
	if err := binary.Write(mw, binary.BigEndian, uint32(2)); err != nil {
		return err
	}
	// Number of objects
	if err := binary.Write(mw, binary.BigEndian, uint32(len(objects))); err != nil {
		return err
	}

	// 2. Objects
	for _, obj := range objects {
		// Convert type string to int
		var typeCode int
		switch obj.Type {
		case "commit":
			typeCode = OBJ_COMMIT
		case "tree":
			typeCode = OBJ_TREE
		case "blob":
			typeCode = OBJ_BLOB
		case "tag":
			typeCode = OBJ_TAG
		default:
			return fmt.Errorf("unknown object type %s", obj.Type)
		}

		// Write Object Header (Type + Size)
		size := uint64(len(obj.Data))

		// First byte: MSB (continuation), 3 bits type, 4 bits size
		// byte1 = (MSB << 7) | (type << 4) | (size & 0x0F)
		// But wait, MSB is 1 if size doesn't fit in 4 bits.

		c := byte((typeCode << 4) | int(size&0x0F))
		size >>= 4
		if size > 0 {
			c |= 0x80
		}
		if _, err := mw.Write([]byte{c}); err != nil {
			return err
		}

		// Subsequent bytes
		for size > 0 {
			c = byte(size & 0x7F)
			size >>= 7
			if size > 0 {
				c |= 0x80
			}
			if _, err := mw.Write([]byte{c}); err != nil {
				return err
			}
		}

		// Compress Data
		zw := zlib.NewWriter(mw)
		if _, err := zw.Write(obj.Data); err != nil {
			return err
		}
		zw.Close()
	}

	// 3. Trailer (SHA-1 Checksum)
	checksum := hasher.Sum(nil)
	if _, err := w.Write(checksum); err != nil {
		return err
	}

	return nil
}
