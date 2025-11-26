package commands

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/vishalpatil/distributed-version-control/internal/config"
	"github.com/vishalpatil/distributed-version-control/internal/network"
	"github.com/vishalpatil/distributed-version-control/internal/packfile"
)

func Push(remote, branch, username, token string) error {
	// Fallback to environment variables
	if username == "" {
		username = os.Getenv("VGIT_USERNAME")
	}
	if token == "" {
		token = os.Getenv("VGIT_TOKEN")
	}

	url := remote
	// Check if remote is a nickname (not a URL)
	if !strings.HasPrefix(url, "http") && !strings.HasPrefix(url, "https") {
		resolved, err := config.GetRemoteURL(remote)
		if err != nil {
			return fmt.Errorf("failed to resolve remote: %w", err)
		}
		if resolved != "" {
			fmt.Printf("Resolved remote %s to %s\n", remote, resolved)
			url = resolved
		}
	}

	if !strings.HasSuffix(url, ".git") {
		url += ".git"
	}

	fmt.Printf("Pushing to %s...\n", url)

	// 1. Discovery
	refs, _, err := network.FetchPushRefs(url, username, token)
	if err != nil {
		return fmt.Errorf("discovery failed: %w", err)
	}

	remoteRefName := "refs/heads/" + branch
	remoteHash := refs[remoteRefName]
	if remoteHash == "" {
		remoteHash = "0000000000000000000000000000000000000000" // New branch
	}

	// 2. Get Local HEAD
	localHash, err := GetHeadCommit()
	if err != nil {
		return err
	}
	if localHash == "" {
		return fmt.Errorf("nothing to push (no commits)")
	}

	if localHash == remoteHash {
		fmt.Println("Everything up-to-date")
		return nil
	}

	// 3. Collect Objects
	// Ideally we find range remoteHash..localHash
	// For now, we send EVERYTHING reachable from localHash (inefficient but works)
	// The server will discard duplicates.
	fmt.Println("Collecting objects...")
	objects, err := packfile.CollectObjects(localHash)
	if err != nil {
		return fmt.Errorf("failed to collect objects: %w", err)
	}
	fmt.Printf("Found %d objects to push.\n", len(objects))

	// 4. Create Packfile
	packBuf := new(bytes.Buffer)
	if err := packfile.WritePackfile(packBuf, objects); err != nil {
		return fmt.Errorf("failed to create packfile: %w", err)
	}

	// 5. Send POST request
	// Body: Pkt-lines + Packfile
	body := new(bytes.Buffer)

	// Command: old new ref\0report-status
	cmd := fmt.Sprintf("%s %s %s\000report-status", remoteHash, localHash, remoteRefName)
	// Pkt-line encoding
	// Length (4 hex) + content + \n
	// Length includes the 4 bytes of length itself.
	// e.g. "0035" + cmd + "\n"

	pktLine := fmt.Sprintf("%04x%s\n", len(cmd)+5, cmd) // +4 for len, +1 for \n
	body.WriteString(pktLine)
	body.WriteString("0000") // Flush packet

	// Append Packfile
	body.Write(packBuf.Bytes())

	reqURL := fmt.Sprintf("%s/git-receive-pack", url)
	req, err := http.NewRequest("POST", reqURL, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-git-receive-pack-request")
	if username != "" && token != "" {
		req.SetBasicAuth(username, token)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("push failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server returned %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// 6. Parse Response (Report Status)
	// Just print it for now
	respBody, _ := io.ReadAll(resp.Body)
	fmt.Println("Push response:")
	fmt.Println(string(respBody))

	return nil
}
