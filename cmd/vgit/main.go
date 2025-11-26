package main

import (
	"fmt"
	"os"

	"github.com/vishalpatil/distributed-version-control/internal/commands"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: vgit <command> [<args>...]\n")
		os.Exit(1)
	}

	switch command := os.Args[1]; command {
	case "init":
		if err := commands.Init("."); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "hash-object":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "usage: vgit hash-object <file>\n")
			os.Exit(1)
		}
		if err := commands.HashObject(os.Args[2], true); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "cat-file":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "usage: vgit cat-file -p <hash>\n")
			os.Exit(1)
		}
		// We assume -p is passed for now, or just the hash as the last argument
		hash := os.Args[len(os.Args)-1]
		if err := commands.CatFile(hash); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "write-tree":
		hash, err := commands.WriteTree(".")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(hash)
	case "commit-tree":
		if len(os.Args) < 4 {
			fmt.Fprintf(os.Stderr, "usage: vgit commit-tree <tree_hash> -m <message> [-p <parent_hash>]\n")
			os.Exit(1)
		}
		treeHash := os.Args[2]
		message := ""
		parentHash := ""

		// Simple argument parsing
		for i := 3; i < len(os.Args); i++ {
			if os.Args[i] == "-m" && i+1 < len(os.Args) {
				message = os.Args[i+1]
				i++
			} else if os.Args[i] == "-p" && i+1 < len(os.Args) {
				parentHash = os.Args[i+1]
				i++
			}
		}

		if message == "" {
			fmt.Fprintf(os.Stderr, "Error: message required\n")
			os.Exit(1)
		}

		hash, err := commands.CommitTree(treeHash, parentHash, message)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(hash)
	case "log":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "usage: vgit log <commit_hash>\n")
			os.Exit(1)
		}
		commitHash := os.Args[2]
		if err := commands.Log(commitHash); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "update-ref":
		if len(os.Args) < 4 {
			fmt.Fprintf(os.Stderr, "usage: vgit update-ref <ref> <hash>\n")
			os.Exit(1)
		}
		ref := os.Args[2]
		hash := os.Args[3]
		if err := commands.UpdateRef(ref, hash); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "commit":
		if len(os.Args) < 4 || os.Args[2] != "-m" {
			fmt.Fprintf(os.Stderr, "usage: vgit commit -m <message>\n")
			os.Exit(1)
		}
		message := os.Args[3]
		if err := commands.Commit(message); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "checkout":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "usage: vgit checkout <commit_hash>\n")
			os.Exit(1)
		}
		commitHash := os.Args[2]
		if err := commands.Checkout(commitHash); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "branch":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "usage: vgit branch <name> [<start_point>]\n")
			os.Exit(1)
		}
		name := os.Args[2]
		startPoint := ""
		if len(os.Args) > 3 {
			startPoint = os.Args[3]
		}
		if err := commands.CreateBranch(name, startPoint); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "add":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "usage: vgit add <file>...\n")
			os.Exit(1)
		}
		files := os.Args[2:]
		if err := commands.Add(files); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "status":
		if err := commands.Status(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "diff":
		if err := commands.Diff(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "Unknown command %s\n", command)
		os.Exit(1)
	}
}
