package ui

import tea "github.com/charmbracelet/bubbletea"

func (a *App) updateWizardTarget(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if a.wizardLoading {
				return a, nil
			}
			if a.wizardTargetInput.Value() == "" {
				a.err = errRequired("target group")
				return a, nil
			}
			a.err = nil
			a.wizardLoading = true
			a.screen = screenWizardTopics
			return a, loadClusterTopicsCmd(a.client)
		case "esc":
			if len(a.groupList.Items()) == 0 {
				a.screen = screenGroupList
				return a, nil
			}
			a.screen = screenWizardTargetChoice
			return a, nil
		}
	}

	var cmd tea.Cmd
	a.wizardTargetInput, cmd = a.wizardTargetInput.Update(msg)
	return a, cmd
}

func (a *App) viewWizardTarget() string {
	s := a.renderHeader("copy offsets: choose target") + "\n\n"
	s += "Source: " + a.wizardSourceLabel + "\n\n"

	if a.wizardLoading {
		s += a.spinner.View() + " Loading source offsets...\n\n"
	}

	s += labelStyle.Render("New target consumer group name") + "\n"
	s += a.wizardTargetInput.View() + "\n\n"
	s += subtitleStyle.Render("Kafka creates the group on first commit.") + "\n\n"

	s += renderError(a.err)
	s += renderFooter("enter: continue   esc: back   ?: help")
	return boxStyle.Render(s)
}
