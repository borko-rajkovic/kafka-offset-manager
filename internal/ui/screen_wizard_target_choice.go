package ui

import tea "github.com/charmbracelet/bubbletea"

// targetChoiceItem is one of the two entries offered on the target-choice
// screen: pick an existing consumer group, or type a brand new name.
type targetChoiceItem struct {
	title string
	desc  string
}

func (i targetChoiceItem) Title() string       { return i.title }
func (i targetChoiceItem) Description() string { return i.desc }
func (i targetChoiceItem) FilterValue() string { return i.title }

func (a *App) updateWizardTargetChoice(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if a.wizardTargetChoiceList.SettingFilter() {
			break
		}
		switch msg.String() {
		case "enter":
			item, ok := a.wizardTargetChoiceList.SelectedItem().(targetChoiceItem)
			if !ok {
				return a, nil
			}
			a.err = nil
			if item.title == "Choose existing group" {
				a.screen = screenWizardTargetExisting
				return a, nil
			}
			a.wizardTargetInput.SetValue("")
			a.wizardTargetInput.Focus()
			a.screen = screenWizardTarget
			return a, nil
		case "esc":
			a.screen = screenGroupList
			return a, nil
		}
	}

	var cmd tea.Cmd
	a.wizardTargetChoiceList, cmd = a.wizardTargetChoiceList.Update(msg)
	return a, cmd
}

func (a *App) viewWizardTargetChoice() string {
	s := a.renderHeader("copy offsets: choose target") + "\n\n"
	s += "Source: " + a.wizardSourceLabel + "\n\n"

	if a.wizardLoading {
		s += a.spinner.View() + " Loading source offsets...\n\n"
	}

	s += a.wizardTargetChoiceList.View()
	s += renderError(a.err)
	s += renderFooter("enter: select   esc: cancel   ?: help")
	return boxStyle.Render(s)
}
