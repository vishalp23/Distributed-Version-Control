package packfile

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/vishalpatil/distributed-version-control/internal/object"
)

// Object types in Packfile
const (
	OBJ_COMMIT    = 1
	OBJ_TREE      = 2
	OBJ_BLOB      = 3
	OBJ_TAG       = 4
	OBJ_OFS_DELTA = 6
	OBJ_REF_DELTA = 7
)

// Unpack reads a packfile stream and extracts objects.
// For now, it just prints what it finds.
func Unpack(r io.Reader) error {
	// Wrap in bufio.Reader to handle zlib over-read
	br := bufio.NewReader(r)

	// 1. Read Header
	// Signature: "PACK" (4 bytes)
	sig := make([]byte, 4)
	if _, err := io.ReadFull(br, sig); err != nil {
		return fmt.Errorf("failed to read signature: %w", err)
	}
	if string(sig) != "PACK" {
		return fmt.Errorf("invalid packfile signature: %s", sig)
	}

	// Version: 4 bytes (Big Endian)
	var version uint32
	if err := binary.Read(br, binary.BigEndian, &version); err != nil {
		return fmt.Errorf("failed to read version: %w", err)
	}
	fmt.Printf("Packfile Version: %d\n", version)

	// Number of objects: 4 bytes (Big Endian)
	var numObjects uint32
	if err := binary.Read(br, binary.BigEndian, &numObjects); err != nil {
		return fmt.Errorf("failed to read num objects: %w", err)
	}
	fmt.Printf("Number of Objects: %d\n", numObjects)

	// 2. Read Objects
	for i := 0; i < int(numObjects); i++ {
		// Read Object Header
		// First byte: MSB (continuation), 3 bits type, 4 bits size
		// Subsequent bytes: MSB (continuation), 7 bits size

		// Simplified reading (assuming small size for now or just standard)
		// We need to read byte by byte

		var firstByte byte
		if err := binary.Read(br, binary.BigEndian, &firstByte); err != nil {
			return err
		}

		objType := (firstByte >> 4) & 0x07
		size := uint64(firstByte & 0x0F)
		shift := 4

		// If MSB is set, read more bytes for size
		for (firstByte & 0x80) != 0 {
			if err := binary.Read(br, binary.BigEndian, &firstByte); err != nil {
				return err
			}
			size |= uint64(firstByte&0x7F) << shift
			shift += 7
		}

		// fmt.Printf("Object %d: Type=%d, Size=%d\n", i, objType, size)

		// Handle Deltas (Not supported yet)
		if objType == OBJ_OFS_DELTA || objType == OBJ_REF_DELTA {
			return fmt.Errorf("delta objects not supported yet (Type %d)", objType)
		}

		// Decompress Data (zlib)
		// Use br (bufio.Reader)
		zr, err := zlib.NewReader(br)
		if err != nil {
			return fmt.Errorf("failed to create zlib reader: %w", err)
		}

		// Read all decompressed data (to advance the stream)
		// In a real implementation, we would store this.
		// Note: zlib reader might read slightly more from underlying reader (buffering).
		// This is tricky in Go's standard library if we want to continue reading the underlying stream.
		// But usually it works if we use io.ReadFull on the zlib reader for exact size?
		// No, size is the UNCOMPRESSED size.

		buf := new(bytes.Buffer)
		if _, err := io.Copy(buf, zr); err != nil {
			return fmt.Errorf("failed to decompress: %w", err)
		}
		zr.Close()

		// fmt.Printf("  Decompressed size: %d\n", buf.Len())

		// Store Object
		var typeStr string
		switch objType {
		case OBJ_COMMIT:
			typeStr = "commit"
		case OBJ_TREE:
			typeStr = "tree"
		case OBJ_BLOB:
			typeStr = "blob"
		case OBJ_TAG:
			typeStr = "tag"
		default:
			return fmt.Errorf("unknown object type %d", objType)
		}

		hash, err := object.WriteObject(buf.Bytes(), typeStr)
		if err != nil {
			return fmt.Errorf("failed to write object: %w", err)
		}
		fmt.Printf("Restored %s %s\n", typeStr, hash)
	}

	return nil
}
