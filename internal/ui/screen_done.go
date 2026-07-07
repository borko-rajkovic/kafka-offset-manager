package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

func (a *App) updateDone(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(tea.KeyMsg); ok {
		return a, a.goToGroupList()
	}
	return a, nil
}

func (a *App) viewDone() string {
	succeeded := a.applyIndex - a.applyFailed
	s := a.renderHeader("done") + "\n\n"
	s += successStyle.Render(fmt.Sprintf(
		"Committed %d/%d offset change(s) to group '%s'.",
		succeeded, len(a.plan), a.wizardTargetInput.Value(),
	)) + "\n"
	if a.applyFailed > 0 {
		s += errorStyle.Render(fmt.Sprintf("%d change(s) failed to commit:", a.applyFailed)) + "\n"
		for _, e := range a.applyErrors {
			s += errorStyle.Render("  "+e) + "\n"
		}
	}
	s += renderFooter("press any key to return to the group list")
	return boxStyle.Render(s)
}
