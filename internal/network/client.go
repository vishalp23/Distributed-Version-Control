package network

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// FetchRefs performs the discovery handshake for git-upload-pack (Clone/Fetch).
func FetchRefs(url string) (map[string]string, string, error) {
	return fetchRefsCommon(url, "git-upload-pack")
}

// FetchPushRefs performs the discovery handshake for git-receive-pack (Push).
func FetchPushRefs(url string, username, token string) (map[string]string, string, error) {
	return fetchRefsCommonWithAuth(url, "git-receive-pack", username, token)
}

func fetchRefsCommon(url, service string) (map[string]string, string, error) {
	return fetchRefsCommonWithAuth(url, service, "", "")
}

func fetchRefsCommonWithAuth(url, service, username, token string) (map[string]string, string, error) {
	// Ensure the URL ends with .git if it's not already there, as per original FetchRefs logic.
	// This ensures consistency with how git URLs are typically handled for discovery.
	if !strings.HasSuffix(url, ".git") {
		url += ".git"
	}
	refsURL := fmt.Sprintf("%s/info/refs?service=%s", url, service)
	req, err := http.NewRequest("GET", refsURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create request: %w", err)
	}

	if username != "" && token != "" {
		req.SetBasicAuth(username, token)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("failed to connect to remote: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, "", fmt.Errorf("remote returned status %d", resp.StatusCode)
	}

	// Validate Content-Type based on the service
	var expectedContentType string
	switch service {
	case "git-upload-pack":
		expectedContentType = "application/x-git-upload-pack-advertisement"
	case "git-receive-pack":
		expectedContentType = "application/x-git-receive-pack-advertisement"
	default:
		// Fallback or error for unknown services
		expectedContentType = fmt.Sprintf("application/x-%s-advertisement", service)
	}

	ct := resp.Header.Get("Content-Type")
	if ct != expectedContentType {
		// GitHub sometimes sends "text/plain" or similar on error, or if auth failed.
		// But for strictness we should warn or error.
		// Let's just return error.
		return nil, "", fmt.Errorf("invalid content-type: %s (expected %s)", ct, expectedContentType)
	}

	return ParseRefs(resp.Body)
}

// FetchPack requests a packfile for the given commit hash.
// FetchPack requests a packfile for the given commits.
func FetchPack(url string, wants, haves []string) (io.ReadCloser, error) {
	if !strings.HasSuffix(url, ".git") {
		url += ".git"
	}
	uploadURL := fmt.Sprintf("%s/git-upload-pack", url)

	// Construct request body
	var bodyBuf bytes.Buffer

	// Wants
	for _, hash := range wants {
		line := fmt.Sprintf("want %s\n", hash)
		fmt.Fprintf(&bodyBuf, "%04x%s", len(line)+4, line)
	}
	bodyBuf.WriteString("0000")

	// Haves
	for _, hash := range haves {
		line := fmt.Sprintf("have %s\n", hash)
		fmt.Fprintf(&bodyBuf, "%04x%s", len(line)+4, line)
	}
	if len(haves) > 0 {
		bodyBuf.WriteString("0000")
	}

	bodyBuf.WriteString("0009done\n")

	req, err := http.NewRequest("POST", uploadURL, &bodyBuf)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-git-upload-pack-request")
	req.Header.Set("Accept", "application/x-git-upload-pack-result")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("remote returned status %d", resp.StatusCode)
	}

	// Consume ACKs/NAKs
	// We need to read until we find the packfile signature "PACK" or end of negotiation.
	// For now, we use a simple heuristic: Skip lines until we see "PACK" or we exhaust a few lines.
	// Ideally, we should use the pktline parser.

	// Let's use a buffered reader to peek/read
	br := bufio.NewReader(resp.Body)

	for {
		// Peek 4 bytes
		peek, err := br.Peek(4)
		if err != nil {
			return nil, err
		}

		if string(peek) == "PACK" {
			// Found packfile start
			break
		}

		// Read pkt-line length
		lenBytes := make([]byte, 4)
		if _, err := io.ReadFull(br, lenBytes); err != nil {
			return nil, err
		}
		lengthStr := string(lenBytes)

		var length int
		fmt.Sscanf(lengthStr, "%x", &length)

		if length == 0 {
			continue // Flush
		}
		if length <= 4 {
			continue
		}

		// Skip content
		discard := make([]byte, length-4)
		if _, err := io.ReadFull(br, discard); err != nil {
			return nil, err
		}

		// Check if it was NAK or ACK
		// fmt.Printf("Negotiation: %s", string(discard))
	}

	// Return the reader (now positioned at PACK)
	// We need to return a ReadCloser that wraps br and closes resp.Body
	return &readCloserWrapper{Reader: br, Closer: resp.Body}, nil
}

type readCloserWrapper struct {
	io.Reader
	io.Closer
}

func (r *readCloserWrapper) Read(p []byte) (int, error) {
	return r.Reader.Read(p)
}

func (r *readCloserWrapper) Close() error {
	return r.Closer.Close()
}
