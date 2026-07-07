package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

// filteredConfigFiles returns the discovered ".properties" files whose name
// contains the current filter text (case-insensitive), preserving the
// sorted order listPropertiesFiles produced.
func (a *App) filteredConfigFiles() []string {
	filter := strings.ToLower(a.configFilterInput.Value())
	if filter == "" {
		return a.configFiles
	}

	var matches []string
	for _, f := range a.configFiles {
		if strings.Contains(strings.ToLower(f), filter) {
			matches = append(matches, f)
		}
	}
	return matches
}

func (a *App) updateConnect(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case connectResultMsg:
		a.connecting = false
		if msg.err != nil {
			a.err = msg.err
			return a, nil
		}
		a.client = msg.client
		a.activeConfigFilePath = msg.activeConfigFilePath
		return a, a.goToGroupList()

	case spinner.TickMsg:
		if a.connecting {
			var cmd tea.Cmd
			a.spinner, cmd = a.spinner.Update(msg)
			return a, cmd
		}
		return a, nil

	case tea.KeyMsg:
		if a.connecting || len(a.configFiles) == 0 {
			if msg.String() == "esc" || msg.String() == "ctrl+c" {
				return a, tea.Quit
			}
			return a, nil
		}
		switch msg.String() {
		case "up", "ctrl+p":
			if a.configSelected > 0 {
				a.configSelected--
			}
			return a, nil
		case "down", "ctrl+n":
			if a.configSelected < len(a.filteredConfigFiles())-1 {
				a.configSelected++
			}
			return a, nil
		case "enter":
			matches := a.filteredConfigFiles()
			if a.configSelected >= len(matches) {
				return a, nil
			}
			a.err = nil
			a.connecting = true
			return a, tea.Batch(connectCmd(matches[a.configSelected]), a.spinner.Tick)
		case "esc", "ctrl+c":
			return a, tea.Quit
		}
	}

	var cmd tea.Cmd
	a.configFilterInput, cmd = a.configFilterInput.Update(msg)

	// The filter text changed, so the set of matches (and therefore what a
	// stale selected index would point at) may have too — clamp back into
	// range rather than leaving it pointing past the end of a now-shorter
	// list.
	if matches := len(a.filteredConfigFiles()); a.configSelected >= matches {
		a.configSelected = matches - 1
	}
	if a.configSelected < 0 {
		a.configSelected = 0
	}
	return a, cmd
}

func (a *App) viewConnect() string {
	s := a.renderHeader("connect to a cluster") + "\n\n"

	if len(a.configFiles) == 0 {
		s += warningStyle.Render("No .properties files found in the current directory.") + "\n\n"
		s += warningStyle.Render("Create one with a bootstrap.servers property (credentials optional) and restart.") + "\n\n"
		s += warningStyle.Render("Example properties file:") + "\n\n"
		s += warningStyleItalic.Render("bootstrap.servers=localhost:9092") + "\n\n"
		s += warningStyleItalic.Render("security.protocol=SASL_SSL") + "\n"
		s += warningStyleItalic.Render("sasl.mechanism=PLAIN") + "\n"
		s += warningStyleItalic.Render("sasl.username=XXXXXXXXXX") + "\n"
		s += warningStyleItalic.Render("sasl.password=XXXXXXXXXX") + "\n\n"
		s += renderError(a.err)
		s += renderFooter("esc: quit   ?: help")
		return boxStyle.Render(s)
	}

	s += labelStyle.Render("Config file (bootstrap-servers, SASL/SSL)") + "\n"
	s += a.configFilterInput.View() + "\n\n"

	matches := a.filteredConfigFiles()
	if len(matches) == 0 {
		s += subtitleStyle.Render("(no matching files)") + "\n"
	}
	for i, f := range matches {
		if i == a.configSelected {
			s += cursorStyle.Render("> "+f) + "\n"
		} else {
			s += "  " + f + "\n"
		}
	}
	s += "\n"

	if a.connecting {
		s += a.spinner.View() + " Connecting...\n"
	}
	s += renderError(a.err)
	s += renderFooter("type to filter   ↑/↓: select   enter: connect   esc: quit   ?: help")
	return boxStyle.Render(s)
}
