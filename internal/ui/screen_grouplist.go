package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/borkorajkovic/kafka-offset-manager/internal/kafka"
)

func (a *App) updateGroupList(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case groupsLoadedMsg:
		a.loadingGroups = false
		if msg.err != nil {
			a.err = msg.err
			return a, nil
		}
		a.err = nil
		items := make([]list.Item, len(msg.groups))
		for i, g := range msg.groups {
			items[i] = groupItem{name: g.Name, state: g.State}
		}
		return a, a.groupList.SetItems(items)

	case tea.KeyMsg:
		if a.groupList.SettingFilter() {
			break
		}
		switch msg.String() {
		case "enter", "v":
			item, ok := a.groupList.SelectedItem().(groupItem)
			if !ok {
				return a, nil
			}
			a.detailGroup = item.name
			a.detailLoading = true
			a.err = nil
			a.status = ""
			a.screen = screenGroupDetail
			return a, loadGroupDetailCmd(a.client, item.name)
		case "c":
			item, ok := a.groupList.SelectedItem().(groupItem)
			if !ok {
				return a, nil
			}
			a.wizardSourceIsFile = false
			a.wizardSourceLabel = "consumer group '" + item.name + "'"
			a.wizardLoading = true
			a.enterWizardTarget()
			return a, loadSourceGroupCmd(a.client, item.name)
		case "i":
			a.wizardSourceIsFile = true
			a.wizardSourceFileInput.SetValue("")
			a.wizardSourceFileInput.Focus()
			a.err = nil
			a.status = ""
			a.screen = screenWizardSourceFile
			return a, nil
		case "n":
			// No source: go straight to picking a target and topics, then
			// only reset-to-earliest/reset-to-latest are offered (there's no
			// source offset to copy or shift). This is how to insert offsets
			// for a group that doesn't exist yet, or fill in partitions no
			// group has ever committed an offset for.
			a.wizardSourceIsFile = false
			a.wizardSourceOffsets = map[kafka.TopicPartition]int64{}
			a.wizardSourceLabel = "(none — inserting new offsets directly)"
			a.wizardLoading = false
			a.enterWizardTarget()
			return a, nil
		case "d":
			item, ok := a.groupList.SelectedItem().(groupItem)
			if !ok {
				return a, nil
			}
			a.status = ""
			if !kafka.IsGroupEmpty(item.state) {
				a.err = fmt.Errorf("cannot delete '%s': it has active consumers (state: %s)", item.name, item.state)
				return a, nil
			}
			a.deleteGroupName = item.name
			a.deleteGroupState = item.state
			a.err = nil
			a.screen = screenConfirmDelete
			return a, nil
		case "r":
			a.loadingGroups = true
			return a, loadGroupsCmd(a.client)
		case "esc":
			if a.client != nil {
				a.client.Close()
				a.client = nil
			}
			a.activeConfigFilePath = ""
			a.screen = screenConnect
			return a, nil
		}
	}

	var cmd tea.Cmd
	a.groupList, cmd = a.groupList.Update(msg)
	return a, cmd
}

// enterWizardTarget resets the target-group selection and routes to the
// choice screen (existing group vs brand new name) — or, if there are no
// existing groups to choose from, straight to the new-name screen since
// there's nothing to choose between.
func (a *App) enterWizardTarget() {
	a.err = nil
	a.status = ""
	a.wizardTargetInput.SetValue("")

	items := a.groupList.Items()
	if len(items) == 0 {
		a.wizardTargetInput.Focus()
		a.screen = screenWizardTarget
		return
	}

	a.wizardTargetGroupList.SetItems(items)
	a.wizardTargetGroupList.Select(0)
	a.wizardTargetChoiceList.Select(0)
	a.screen = screenWizardTargetChoice
}

func (a *App) viewGroupList() string {
	s := a.renderHeader("consumer groups") + "\n\n"
	if a.loadingGroups {
		s += a.spinner.View() + " Loading groups...\n"
	}
	s += renderError(a.err)
	if a.status != "" {
		s += successStyle.Render(a.status) + "\n"
	}
	s += a.groupList.View()
	s += renderFooter("enter/v: view  c: copy  i: import  n: insert new  d: delete  r: refresh  esc: disconnect  ?: help  ctrl+c: quit")
	return s
}
