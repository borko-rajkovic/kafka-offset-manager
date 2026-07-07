package ui

import tea "github.com/charmbracelet/bubbletea"

func (a *App) updateWizardTargetExisting(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if a.wizardTargetGroupList.SettingFilter() {
			break
		}
		switch msg.String() {
		case "enter":
			if a.wizardLoading {
				return a, nil
			}
			item, ok := a.wizardTargetGroupList.SelectedItem().(groupItem)
			if !ok {
				return a, nil
			}
			a.wizardTargetInput.SetValue(item.name)
			a.err = nil
			a.wizardLoading = true
			a.screen = screenWizardTopics
			return a, loadClusterTopicsCmd(a.client)
		case "esc":
			a.screen = screenWizardTargetChoice
			return a, nil
		}
	}

	var cmd tea.Cmd
	a.wizardTargetGroupList, cmd = a.wizardTargetGroupList.Update(msg)
	return a, cmd
}

func (a *App) viewWizardTargetExisting() string {
	s := a.renderHeader("copy offsets: choose target") + "\n\n"
	s += "Source: " + a.wizardSourceLabel + "\n\n"

	if a.wizardLoading {
		s += a.spinner.View() + " Loading source offsets...\n\n"
	}

	s += a.wizardTargetGroupList.View()
	s += renderError(a.err)
	s += renderFooter("enter: continue   esc: back   ?: help")
	return boxStyle.Render(s)
}
