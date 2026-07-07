package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/borkorajkovic/kafka-offset-manager/internal/kafka"
)

func (a *App) updateWizardSourceFile(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case sourceFileLoadedMsg:
		a.wizardLoading = false
		if msg.err != nil {
			a.err = msg.err
			return a, nil
		}
		a.err = nil
		offsetsByTP := make(map[kafka.TopicPartition]int64, len(msg.exported.Offsets))
		for _, entry := range msg.exported.Offsets {
			offsetsByTP[kafka.TopicPartition{Topic: entry.Topic, Partition: entry.Partition}] = entry.Offset
		}
		a.wizardSourceOffsets = offsetsByTP
		a.wizardSourceLabel = "file '" + a.wizardSourceFileInput.Value() + "'"
		a.wizardTargetInput.SetValue("")
		a.wizardTargetInput.Focus()
		a.screen = screenWizardTarget
		return a, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if a.wizardSourceFileInput.Value() == "" {
				a.err = errRequired("file path")
				return a, nil
			}
			a.err = nil
			a.wizardLoading = true
			return a, loadSourceFileCmd(a.wizardSourceFileInput.Value())
		case "esc":
			a.screen = screenGroupList
			return a, nil
		}
	}

	var cmd tea.Cmd
	a.wizardSourceFileInput, cmd = a.wizardSourceFileInput.Update(msg)
	a.wizardSourceFileInput.SetSuggestions(pathSuggestions(a.wizardSourceFileInput.Value()))
	return a, cmd
}

func (a *App) viewWizardSourceFile() string {
	s := a.renderHeader("import offsets from file") + "\n\n"
	s += labelStyle.Render("Path to a previously exported offsets JSON file") + "\n"
	s += a.wizardSourceFileInput.View() + "\n\n"
	s += subtitleStyle.Render("tab: accept suggestion   ↑/↓: cycle matches") + "\n\n"
	if a.wizardLoading {
		s += a.spinner.View() + " Loading...\n"
	}
	s += renderError(a.err)
	s += renderFooter("enter: load   esc: cancel")
	return boxStyle.Render(s)
}
