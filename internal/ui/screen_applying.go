package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
)

func (a *App) updateApplying(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case commitStepMsg:
		if msg.err != nil {
			a.applyFailed++
			change := a.plan[msg.index]
			a.applyErrors = append(a.applyErrors, fmt.Sprintf("%s-%d: %s", change.Topic, change.Partition, msg.err))
		}
		next := msg.index + 1
		a.applyIndex = next
		percentCmd := a.progress.SetPercent(float64(next) / float64(len(a.plan)))

		if next < len(a.plan) {
			return a, tea.Batch(percentCmd, commitOneCmd(a.client, a.wizardTargetInput.Value(), a.plan[next], next))
		}

		a.screen = screenDone
		return a, percentCmd

	case progress.FrameMsg:
		progressModel, cmd := a.progress.Update(msg)
		a.progress = progressModel.(progress.Model)
		return a, cmd
	}

	return a, nil
}

func (a *App) viewApplying() string {
	s := a.renderHeader("applying offset changes") + "\n\n"
	s += fmt.Sprintf("Committing to group '%s'...\n\n", a.wizardTargetInput.Value())
	s += a.progress.View() + "\n\n"
	s += fmt.Sprintf("%d/%d applied", a.applyIndex, len(a.plan))
	if a.applyFailed > 0 {
		s += errorStyle.Render(fmt.Sprintf("  (%d failed)", a.applyFailed))
	}
	return boxStyle.Render(s)
}
