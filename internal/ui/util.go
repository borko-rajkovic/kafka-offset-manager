package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/borkorajkovic/kafka-offset-manager/internal/kafka"
)

func errRequired(field string) error {
	return fmt.Errorf("%s is required", field)
}

func errInvalidShift(raw string) error {
	return fmt.Errorf("invalid shift amount %q, expected an integer like +100 or -20", raw)
}

func offsetStr(v *int64) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("%d", *v)
}

// formatSkipped renders a bounded, human-readable list of partitions
// skipped because copy/shift needs a source offset the partition doesn't
// have. Capped so a huge skip list doesn't blow out the screen, but the
// count itself is never hidden.
func formatSkipped(tps []kafka.TopicPartition, max int) string {
	if len(tps) == 0 {
		return ""
	}
	shown := tps
	if len(shown) > max {
		shown = shown[:max]
	}
	parts := make([]string, len(shown))
	for i, tp := range shown {
		parts[i] = fmt.Sprintf("%s-%d", tp.Topic, tp.Partition)
	}
	suffix := ""
	if len(tps) > max {
		suffix = fmt.Sprintf(", ... (+%d more)", len(tps)-max)
	}
	return strings.Join(parts, ", ") + suffix
}

// listPropertiesFiles lists ".properties" files in the current directory,
// sorted by name. Returns nil (no files, not an error) if the directory
// can't be read.
func listPropertiesFiles() []string {
	entries, err := os.ReadDir(".")
	if err != nil {
		return nil
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(entry.Name(), ".properties") {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)
	return files
}

// pathSuggestions lists the directory implied by partial (or the current
// directory, if partial has no "/" yet) so a file-path textinput can
// autocomplete like a shell: tab accepts the top match, up/down (or
// ctrl+p/ctrl+n) cycles through every entry, matched by prefix against
// whatever's typed after the last "/". Directories get a trailing "/" so
// completion can continue into them. Returns nil (no suggestions, not an
// error) if the directory can't be read.
func pathSuggestions(partial string) []string {
	dir, prefix := filepath.Split(partial)
	readDir := dir
	if readDir == "" {
		readDir = "."
	}

	entries, err := os.ReadDir(readDir)
	if err != nil {
		return nil
	}

	var suggestions []string
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(prefix, ".") && strings.HasPrefix(name, ".") {
			continue // hide dotfiles unless the user is explicitly typing one
		}
		full := dir + name
		if entry.IsDir() {
			full += "/"
		}
		suggestions = append(suggestions, full)
	}
	sort.Strings(suggestions)
	return suggestions
}
