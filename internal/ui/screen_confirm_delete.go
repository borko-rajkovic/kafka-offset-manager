package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

func (a *App) updateConfirmDelete(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case groupDeletedMsg:
		a.deleting = false
		a.screen = screenGroupList
		if msg.err != nil {
			a.err = fmt.Errorf("deleting group '%s': %w", msg.group, msg.err)
			a.status = ""
			return a, nil
		}
		a.err = nil
		a.status = fmt.Sprintf("Deleted group '%s'", msg.group)
		a.loadingGroups = true
		return a, loadGroupsCmd(a.client)

	case tea.KeyMsg:
		if a.deleting {
			return a, nil
		}
		switch msg.String() {
		case "y", "enter":
			a.deleting = true
			a.err = nil
			return a, deleteGroupCmd(a.client, a.deleteGroupName)
		case "n", "esc":
			a.screen = screenGroupList
			return a, nil
		}
	}

	return a, nil
}

func (a *App) viewConfirmDelete() string {
	s := a.renderHeader("delete consumer group") + "\n\n"
	s += fmt.Sprintf("Delete group %s (state: %s)?\n\n", labelStyle.Render(a.deleteGroupName), a.deleteGroupState)
	s += errorStyle.Render("This cannot be undone.") + "\n\n"

	if a.deleting {
		s += a.spinner.View() + " Deleting...\n"
	}
	s += renderError(a.err)
	s += renderFooter("y/enter: confirm delete   n/esc: cancel")
	return boxStyle.Render(s)
}
