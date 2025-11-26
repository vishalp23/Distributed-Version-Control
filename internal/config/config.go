package config

import (
	"os"
	"os/user"
)

type Config struct {
	AuthorName  string
	AuthorEmail string
}

// GetConfig returns the current configuration.
// Priority:
// 1. Environment variables (VGIT_AUTHOR_NAME, VGIT_AUTHOR_EMAIL)
// 2. Default (System user, unknown@example.com)
// In a real git, we would read ~/.gitconfig
func GetConfig() Config {
	name := os.Getenv("VGIT_AUTHOR_NAME")
	if name == "" {
		// Try to get system user name
		currentUser, err := user.Current()
		if err == nil && currentUser.Name != "" {
			name = currentUser.Name
		} else if err == nil {
			name = currentUser.Username
		} else {
			name = "Unknown User"
		}
	}

	email := os.Getenv("VGIT_AUTHOR_EMAIL")
	if email == "" {
		email = "unknown@example.com"
	}

	return Config{
		AuthorName:  name,
		AuthorEmail: email,
	}
}
