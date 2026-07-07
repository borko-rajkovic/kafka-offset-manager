// Command kafka-offset-manager is an interactive terminal UI for browsing Kafka
// consumer groups and copying/shifting/resetting their committed offsets.
// It covers the same feature set as kafka-offset-manager's copy-offsets subcommand
// (Java CLI), plus a couple of TUI-only additions: browsing groups
// interactively and exporting/importing offsets to/from a JSON file.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/borkorajkovic/kafka-offset-manager/internal/ui"
)

func main() {
	app := ui.NewApp()

	program := tea.NewProgram(app, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
