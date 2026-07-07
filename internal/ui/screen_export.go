package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

func (a *App) updateExportPath(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case exportDoneMsg:
		a.screen = a.exportReturnTo
		if msg.err != nil {
			a.err = msg.err
			a.status = ""
			return a, nil
		}
		a.err = nil
		a.status = fmt.Sprintf("Exported %d offset(s) to %s", len(a.exportEntries), msg.path)
		return a, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if a.exportPathInput.Value() == "" {
				a.err = errRequired("output file path")
				return a, nil
			}
			a.err = nil
			return a, exportEntriesCmd(a.exportPathInput.Value(), a.exportGroup, a.exportEntries)
		case "esc":
			a.screen = a.exportReturnTo
			return a, nil
		}
	}

	var cmd tea.Cmd
	a.exportPathInput, cmd = a.exportPathInput.Update(msg)
	a.exportPathInput.SetSuggestions(pathSuggestions(a.exportPathInput.Value()))
	return a, cmd
}

func (a *App) viewExportPath() string {
	s := a.renderHeader("export offsets") + "\n\n"
	s += fmt.Sprintf("Exporting %d offset(s) from group '%s'\n\n", len(a.exportEntries), a.exportGroup)
	s += labelStyle.Render("Output file path") + "\n"
	s += a.exportPathInput.View() + "\n\n"
	s += subtitleStyle.Render("tab: accept suggestion   ↑/↓: cycle matches") + "\n\n"
	s += renderError(a.err)
	s += renderFooter("enter: export   esc: cancel")
	return boxStyle.Render(s)
}
