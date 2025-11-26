package commands

import (
	"fmt"

	"github.com/vishalpatil/distributed-version-control/internal/config"
)

func Remote(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: vgit remote add <name> <url>")
	}

	subcmd := args[0]
	switch subcmd {
	case "add":
		if len(args) < 3 {
			return fmt.Errorf("usage: vgit remote add <name> <url>")
		}
		name := args[1]
		url := args[2]
		if err := config.AddRemote(name, url); err != nil {
			return err
		}
		fmt.Printf("Remote %s added.\n", name)
	default:
		return fmt.Errorf("unknown subcommand: %s", subcmd)
	}
	return nil
}
