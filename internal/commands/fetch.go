package commands

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/vishalpatil/distributed-version-control/internal/config"
	"github.com/vishalpatil/distributed-version-control/internal/network"
	"github.com/vishalpatil/distributed-version-control/internal/packfile"
)

func Fetch(remote string) error {
	if remote == "" {
		remote = "origin"
	}

	// 1. Resolve URL
	url := remote
	if !strings.HasPrefix(url, "http") {
		resolved, err := config.GetRemoteURL(remote)
		if err != nil {
			return err
		}
		if resolved == "" {
			return fmt.Errorf("remote '%s' not found", remote)
		}
		url = resolved
	}

	fmt.Printf("Fetching %s...\n", remote)

	// 2. Discovery
	refs, _, err := network.FetchRefs(url)
	if err != nil {
		return err
	}

	// 3. Determine Wants (Remote branches)
	var wants []string
	var refNames []string

	for name, hash := range refs {
		if strings.HasPrefix(name, "refs/heads/") {
			wants = append(wants, hash)
			refNames = append(refNames, name)
		}
	}

	if len(wants) == 0 {
		fmt.Println("Nothing to fetch.")
		return nil
	}

	// 4. Determine Haves (Local HEAD)
	// Ideally we send all local tips. For now just HEAD.
	var haves []string
	headHash, _ := GetHeadCommit()
	if headHash != "" {
		haves = append(haves, headHash)
	}

	// 5. Fetch Packfile
	fmt.Printf("Fetching %d refs...\n", len(wants))
	packBody, err := network.FetchPack(url, wants, haves)
	if err != nil {
		return err
	}
	defer packBody.Close()

	// 6. Save and Unpack
	// We can unpack directly from stream?
	// packfile.Unpack takes io.Reader (specifically a file usually, but bufio reader works)
	// But Unpack currently seeks? No, my Unpack uses bufio and reads sequentially.
	// Let's try passing packBody directly wrapped in bufio.
	// Wait, Unpack might need Seek if we implement delta resolution properly later.
	// For safety, let's save to temp file.

	tmpFile, err := os.CreateTemp("", "vgit-fetch-*.pack")
	if err != nil {
		return err
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := io.Copy(tmpFile, packBody); err != nil {
		return err
	}

	// Rewind
	if _, err := tmpFile.Seek(0, 0); err != nil {
		return err
	}

	if err := packfile.Unpack(tmpFile); err != nil {
		return fmt.Errorf("unpack failed: %w", err)
	}

	// 7. Update Remote Refs
	// .git/refs/remotes/<remote>/<branch>
	for i, name := range refNames {
		hash := wants[i]
		branchName := strings.TrimPrefix(name, "refs/heads/")

		remoteRefPath := filepath.Join(".git", "refs", "remotes", remote, branchName)
		if err := os.MkdirAll(filepath.Dir(remoteRefPath), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(remoteRefPath, []byte(hash+"\n"), 0644); err != nil {
			return err
		}
		// fmt.Printf("Updated %s to %s\n", remoteRefPath, hash)
	}

	return nil
}
