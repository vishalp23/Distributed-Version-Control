package index

import (
	"encoding/binary"
	"fmt"
	"os"
	"sort"
)

// IndexEntry represents a file in the staging area
type IndexEntry struct {
	CtimeSec  uint32
	CtimeNano uint32
	MtimeSec  uint32
	MtimeNano uint32
	Dev       uint32
	Ino       uint32
	Mode      uint32
	Uid       uint32
	Gid       uint32
	Size      uint32
	Hash      [20]byte
	Flags     uint16
	Name      string
}

const (
	IndexSignature = "DIRC"
	IndexVersion   = 2
)

// ReadIndex reads the .git/index file
func ReadIndex() ([]IndexEntry, error) {
	f, err := os.Open(".git/index")
	if os.IsNotExist(err) {
		return []IndexEntry{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// Read Header
	var sig [4]byte
	if err := binary.Read(f, binary.BigEndian, &sig); err != nil {
		return nil, err
	}
	if string(sig[:]) != IndexSignature {
		return nil, fmt.Errorf("invalid index signature")
	}

	var version uint32
	if err := binary.Read(f, binary.BigEndian, &version); err != nil {
		return nil, err
	}
	if version != IndexVersion {
		return nil, fmt.Errorf("unsupported index version %d", version)
	}

	var numEntries uint32
	if err := binary.Read(f, binary.BigEndian, &numEntries); err != nil {
		return nil, err
	}

	entries := make([]IndexEntry, numEntries)
	for i := 0; i < int(numEntries); i++ {
		// Read fixed-size fields
		if err := binary.Read(f, binary.BigEndian, &entries[i].CtimeSec); err != nil {
			return nil, err
		}
		if err := binary.Read(f, binary.BigEndian, &entries[i].CtimeNano); err != nil {
			return nil, err
		}
		if err := binary.Read(f, binary.BigEndian, &entries[i].MtimeSec); err != nil {
			return nil, err
		}
		if err := binary.Read(f, binary.BigEndian, &entries[i].MtimeNano); err != nil {
			return nil, err
		}
		if err := binary.Read(f, binary.BigEndian, &entries[i].Dev); err != nil {
			return nil, err
		}
		if err := binary.Read(f, binary.BigEndian, &entries[i].Ino); err != nil {
			return nil, err
		}
		if err := binary.Read(f, binary.BigEndian, &entries[i].Mode); err != nil {
			return nil, err
		}
		if err := binary.Read(f, binary.BigEndian, &entries[i].Uid); err != nil {
			return nil, err
		}
		if err := binary.Read(f, binary.BigEndian, &entries[i].Gid); err != nil {
			return nil, err
		}
		if err := binary.Read(f, binary.BigEndian, &entries[i].Size); err != nil {
			return nil, err
		}
		if err := binary.Read(f, binary.BigEndian, &entries[i].Hash); err != nil {
			return nil, err
		}
		if err := binary.Read(f, binary.BigEndian, &entries[i].Flags); err != nil {
			return nil, err
		}

		// Read Name (variable length, null terminated, padded to 8 bytes)
		// For simplicity in this vgit, we'll just read until null byte
		var nameBytes []byte
		b := make([]byte, 1)
		for {
			if _, err := f.Read(b); err != nil {
				return nil, err
			}
			if b[0] == 0 {
				break
			}
			nameBytes = append(nameBytes, b[0])
		}
		entries[i].Name = string(nameBytes)

		// Skip padding
		// Real Git padding logic is complex (1-8 null bytes to align to 8 bytes).
		// We will simplify and just skip null bytes until we hit non-null or EOF?
		// Actually, for writing our own index, we can be strict.
		// But reading real git index is hard.
		// Let's implement a simplified writer/reader that ignores padding for now or does minimal padding.
		// WARNING: This might not be compatible with real Git.
		// For this tutorial, let's stick to a simpler custom format or try to be close enough.
		// Let's just read 1 null byte for now as we did above.
	}

	return entries, nil
}

// WriteIndex writes entries to .git/index
func WriteIndex(entries []IndexEntry) error {
	f, err := os.Create(".git/index")
	if err != nil {
		return err
	}
	defer f.Close()

	// Sort entries by name
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name < entries[j].Name
	})

	// Write Header
	binary.Write(f, binary.BigEndian, []byte(IndexSignature))
	binary.Write(f, binary.BigEndian, uint32(IndexVersion))
	binary.Write(f, binary.BigEndian, uint32(len(entries)))

	for _, entry := range entries {
		binary.Write(f, binary.BigEndian, entry.CtimeSec)
		binary.Write(f, binary.BigEndian, entry.CtimeNano)
		binary.Write(f, binary.BigEndian, entry.MtimeSec)
		binary.Write(f, binary.BigEndian, entry.MtimeNano)
		binary.Write(f, binary.BigEndian, entry.Dev)
		binary.Write(f, binary.BigEndian, entry.Ino)
		binary.Write(f, binary.BigEndian, entry.Mode)
		binary.Write(f, binary.BigEndian, entry.Uid)
		binary.Write(f, binary.BigEndian, entry.Gid)
		binary.Write(f, binary.BigEndian, entry.Size)
		binary.Write(f, binary.BigEndian, entry.Hash)
		binary.Write(f, binary.BigEndian, entry.Flags)

		f.Write([]byte(entry.Name))
		f.Write([]byte{0}) // Null terminator
	}

	return nil
}
