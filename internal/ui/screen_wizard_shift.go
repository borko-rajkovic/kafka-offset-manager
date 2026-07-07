package ui

import (
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (a *App) updateWizardShift(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "enter":
			raw := strings.TrimSpace(a.wizardShiftInput.Value())
			amount, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || raw == "" {
				a.err = errInvalidShift(raw)
				return a, nil
			}
			a.err = nil
			a.wizardShiftAmount = amount
			a.planLoading = true
			a.screen = screenPlan
			return a, a.startComputePlan()
		case "esc":
			a.screen = screenWizardMode
			return a, nil
		}
	}

	var cmd tea.Cmd
	a.wizardShiftInput, cmd = a.wizardShiftInput.Update(msg)
	return a, cmd
}

func (a *App) viewWizardShift() string {
	s := a.renderHeader("copy offsets: shift amount") + "\n\n"
	s += labelStyle.Render("Shift by (e.g. +100 or -20)") + "\n"
	s += a.wizardShiftInput.View() + "\n\n"
	s += renderError(a.err)
	s += renderFooter("enter: continue   esc: back")
	return boxStyle.Render(s)
}
