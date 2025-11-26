package diff

import (
	"fmt"
	"strings"
)

// Diff compares two strings and returns a formatted diff output.
// This is a simplified implementation that compares line by line.
// It does NOT use the Myers Diff Algorithm, so it won't be minimal.
func Diff(path string, oldContent, newContent string) string {
	oldLines := strings.Split(oldContent, "\n")
	newLines := strings.Split(newContent, "\n")

	var output strings.Builder
	hasDiff := false

	// Naive comparison: just iterate and compare index by index
	// This will fail miserably if lines are inserted/deleted in the middle.
	// A slightly better naive approach: Longest Common Subsequence is hard.
	// Let's stick to the absolute simplest:
	// If lines differ, show -old +new.

	// Actually, let's try a very basic "sync" heuristic.
	// If we find a mismatch, we look ahead to see if we can re-sync.

	i, j := 0, 0
	for i < len(oldLines) || j < len(newLines) {
		if i < len(oldLines) && j < len(newLines) && oldLines[i] == newLines[j] {
			// Lines match
			i++
			j++
		} else {
			hasDiff = true
			// Mismatch.
			// Heuristic: Check if newLines[j] exists later in oldLines (deletion)
			// or if oldLines[i] exists later in newLines (insertion)

			// For this educational project, let's just dump the mismatch block
			if i < len(oldLines) {
				output.WriteString(fmt.Sprintf("\x1b[31m-%s\x1b[0m\n", oldLines[i]))
				i++
			}
			if j < len(newLines) {
				output.WriteString(fmt.Sprintf("\x1b[32m+%s\x1b[0m\n", newLines[j]))
				j++
			}
		}
	}

	if hasDiff {
		return fmt.Sprintf("diff --git a/%s b/%s\n%s", path, path, output.String())
	}
	return ""
}
