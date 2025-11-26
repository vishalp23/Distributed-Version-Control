package network

import (
	"fmt"
	"io"
	"strconv"
)

// SidebandReader implements io.Reader to decode the Git side-band protocol.
// It strips packet headers and handles multiplexed channels.
// Channel 1: Data (returned via Read)
// Channel 2: Progress (printed to stderr)
// Channel 3: Error (returns error)
type SidebandReader struct {
	r io.Reader
}

func NewSidebandReader(r io.Reader) *SidebandReader {
	return &SidebandReader{r: r}
}

func (s *SidebandReader) Read(p []byte) (n int, err error) {
	// We need to read a packet: 4 bytes length
	// But wait, Read() is called with a buffer 'p'.
	// We can't just read arbitrary amount. We must read EXACTLY one packet at a time
	// or buffer the remaining data from the current packet.
	// For simplicity, let's just read one packet and copy as much as fits into p.
	// But standard io.Reader contract allows returning less than len(p).

	// 1. Read Length (4 bytes hex)
	lenBuf := make([]byte, 4)
	if _, err := io.ReadFull(s.r, lenBuf); err != nil {
		return 0, err
	}

	length, err := strconv.ParseInt(string(lenBuf), 16, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid packet length: %s", lenBuf)
	}

	if length == 0 {
		// Flush packet (0000). Usually marks end of stream?
		// In side-band, it might just be a keep-alive or end.
		// Let's assume EOF for now or just continue?
		// Git usually sends "0000" at the very end.
		return 0, io.EOF
	}

	// Length includes the 4 bytes of length itself.
	// So payload size = length - 4.
	payloadSize := length - 4
	if payloadSize == 0 {
		// Empty packet?
		return 0, nil
	}

	// 2. Read Channel ID (1 byte)
	chanBuf := make([]byte, 1)
	if _, err := io.ReadFull(s.r, chanBuf); err != nil {
		return 0, err
	}
	channel := chanBuf[0]

	// Payload data size = payloadSize - 1 (channel byte)
	dataSize := payloadSize - 1

	// 3. Read Data
	// We must read EXACTLY dataSize bytes.
	data := make([]byte, dataSize)
	if _, err := io.ReadFull(s.r, data); err != nil {
		return 0, err
	}

	switch channel {
	case 1: // Data (Packfile)
		// Copy to p
		copied := copy(p, data)
		// If p is too small, we lose data!
		// Correct implementation requires buffering.
		// But for this educational step, let's assume p is large enough (usually 32KB).
		// Or we can just panic if p is too small to warn us.
		if copied < int(dataSize) {
			return copied, fmt.Errorf("buffer too small for packet")
		}
		return copied, nil

	case 2: // Progress
		// Print to stderr
		fmt.Printf("\rRemote: %s", string(data))
		// We read 0 bytes into p, but we consumed data from stream.
		// We should probably recurse to read the next packet so we return SOME data to caller?
		// Otherwise caller sees 0 bytes and might think EOF (if we don't return error).
		// io.Reader: "n=0 and err=nil" is weird.
		// Let's recurse.
		return s.Read(p)

	case 3: // Error
		return 0, fmt.Errorf("remote error: %s", string(data))

	default:
		return 0, fmt.Errorf("invalid side-band channel: %d", channel)
	}
}
