package commands

import (
	"fmt"
	"io"
	"os"

	"path/filepath"
	"strings"

	"github.com/vishalpatil/distributed-version-control/internal/network"
	"github.com/vishalpatil/distributed-version-control/internal/packfile"
)

func Clone(url string) error {
	fmt.Printf("Cloning from %s...\n", url)

	// Step 1: Discovery
	refs, caps, err := network.FetchRefs(url)
	if err != nil {
		return err
	}

	fmt.Println("--- Remote Refs ---")
	for name, hash := range refs {
		fmt.Printf("%s -> %s\n", name, hash)
	}
	fmt.Printf("Capabilities: %s\n", caps)
	fmt.Println("-------------------")

	// Step 2: Negotiation (Fetch Packfile)
	// Find HEAD hash
	headHash, ok := refs["HEAD"]
	if !ok {
		// Fallback to master or main
		if h, ok := refs["refs/heads/master"]; ok {
			headHash = h
		} else if h, ok := refs["refs/heads/main"]; ok {
			headHash = h
		} else {
			return fmt.Errorf("could not find HEAD, master, or main")
		}
	}

	fmt.Printf("Fetching packfile for commit %s...\n", headHash)
	packBody, err := network.FetchPack(url, []string{headHash}, nil)
	if err != nil {
		return err
	}
	defer packBody.Close()

	// Save to file for inspection
	outFile, err := os.Create("temp.pack")
	if err != nil {
		return err
	}
	defer outFile.Close()

	n, err := io.Copy(outFile, packBody)
	if err != nil {
		return fmt.Errorf("failed to save packfile: %w", err)
	}
	fmt.Printf("Received %d bytes. Saved to temp.pack\n", n)

	// Step 3: Unpack
	// Re-open file for reading
	inFile, err := os.Open("temp.pack")
	if err != nil {
		return err
	}
	defer inFile.Close()

	fmt.Println("--- Unpacking ---")
	if err := packfile.Unpack(inFile); err != nil {
		return fmt.Errorf("unpack failed: %w", err)
	}
	fmt.Println("-----------------")

	// Step 4: Checkout
	// Find branch name matching HEAD
	var branchName string
	for name, hash := range refs {
		if hash == headHash && name != "HEAD" && strings.HasPrefix(name, "refs/heads/") {
			branchName = strings.TrimPrefix(name, "refs/heads/")
			break
		}
	}
	if branchName == "" {
		branchName = "master" // Default fallback
	}

	fmt.Printf("Checking out branch '%s'...\n", branchName)

	// Create branch ref
	branchRefPath := filepath.Join(".git", "refs", "heads", branchName)
	if err := os.MkdirAll(filepath.Dir(branchRefPath), 0755); err != nil {
		return fmt.Errorf("failed to create refs dir: %w", err)
	}
	if err := os.WriteFile(branchRefPath, []byte(headHash+"\n"), 0644); err != nil {
		return fmt.Errorf("failed to write branch ref: %w", err)
	}

	// Call Checkout
	if err := Checkout(branchName); err != nil {
		return fmt.Errorf("checkout failed: %w", err)
	}

	return nil
}
