package network

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// ParseRefs parses the discovery response body.
// Returns a map of RefName -> CommitHash, and the capabilities string.
func ParseRefs(body io.Reader) (map[string]string, string, error) {
	refs := make(map[string]string)
	var capabilities string

	// Use a buffered reader
	r := bufio.NewReader(body)

	for {
		// Read 4 bytes length
		lengthBytes := make([]byte, 4)
		_, err := io.ReadFull(r, lengthBytes)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, "", err
		}

		lengthStr := string(lengthBytes)
		if lengthStr == "0000" {
			continue // Flush packet
		}

		// Parse hex length
		var length int
		_, err = fmt.Sscanf(lengthStr, "%x", &length)
		if err != nil {
			return nil, "", fmt.Errorf("invalid pkt-line length: %s", lengthStr)
		}

		if length <= 4 {
			continue // Empty packet or just length
		}

		// Read content (length - 4)
		contentBytes := make([]byte, length-4)
		_, err = io.ReadFull(r, contentBytes)
		if err != nil {
			return nil, "", err
		}

		content := string(contentBytes)
		// Trim newline if present
		content = strings.TrimSuffix(content, "\n")

		// Skip service announcement
		if strings.HasPrefix(content, "#") {
			continue
		}

		// Format: <hash> <ref>[\0capabilities]
		parts := strings.SplitN(content, "\000", 2)
		refPart := parts[0]

		if len(parts) > 1 {
			capabilities = parts[1]
		}

		// Split hash and ref name
		refParts := strings.Fields(refPart)
		if len(refParts) >= 2 {
			hash := refParts[0]
			name := refParts[1]
			refs[name] = hash
		}
	}

	return refs, capabilities, nil
}
