package ui

import (
	"sort"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

func (a *App) updateWizardTopics(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case clusterTopicsLoadedMsg:
		a.wizardLoading = false
		if msg.err != nil {
			a.err = msg.err
			return a, nil
		}
		a.err = nil
		a.wizardTopicList.SetItems(a.buildTopicItems(msg.topics))
		return a, nil

	case tea.KeyMsg:
		if a.wizardLoading || a.wizardTopicList.SettingFilter() {
			break
		}
		switch msg.String() {
		case " ":
			item, ok := a.wizardTopicList.SelectedItem().(topicItem)
			if !ok {
				return a, nil
			}
			item.selected = !item.selected
			cmd := a.wizardTopicList.SetItem(a.wizardTopicList.Index(), item)
			sortTopicItems(a.wizardTopicList.Items())
			selectTopicItemByName(&a.wizardTopicList, item.name)
			return a, cmd
		case "a":
			items := a.wizardTopicList.Items()
			allSelected := true
			for _, it := range items {
				if ti, ok := it.(topicItem); ok && !ti.selected {
					allSelected = false
					break
				}
			}
			focusName := ""
			if ti, ok := a.wizardTopicList.SelectedItem().(topicItem); ok {
				focusName = ti.name
			}
			var cmds []tea.Cmd
			for i, it := range items {
				if ti, ok := it.(topicItem); ok {
					ti.selected = !allSelected
					cmds = append(cmds, a.wizardTopicList.SetItem(i, ti))
				}
			}
			sortTopicItems(a.wizardTopicList.Items())
			selectTopicItemByName(&a.wizardTopicList, focusName)
			return a, tea.Batch(cmds...)
		case "enter":
			if len(selectedTopicNames(a.wizardTopicList.Items())) == 0 {
				a.err = errRequired("at least one topic")
				return a, nil
			}
			a.err = nil
			a.resetModeList()
			a.screen = screenWizardMode
			return a, nil
		case "esc":
			a.screen = screenGroupList
			return a, nil
		}
	}

	var cmd tea.Cmd
	a.wizardTopicList, cmd = a.wizardTopicList.Update(msg)
	return a, cmd
}

// buildTopicItems merges every topic on the cluster with the topics the
// current source (if any) has offsets for. Source-covered topics are
// pre-selected, since that's almost always what a group-to-group or
// file-to-group copy wants; cluster-only topics start unselected since
// they're only usable with reset-to-earliest/latest and including them by
// default on a large cluster would be surprising.
func (a *App) buildTopicItems(clusterTopics []string) []list.Item {
	hasSource := map[string]bool{}
	for tp := range a.wizardSourceOffsets {
		hasSource[tp.Topic] = true
	}

	names := map[string]bool{}
	for _, t := range clusterTopics {
		names[t] = true
	}
	for t := range hasSource {
		names[t] = true
	}

	sorted := make([]string, 0, len(names))
	for t := range names {
		sorted = append(sorted, t)
	}
	sort.Strings(sorted)

	items := make([]list.Item, len(sorted))
	for i, t := range sorted {
		items[i] = topicItem{name: t, selected: hasSource[t], hasSource: hasSource[t]}
	}
	sortTopicItems(items)
	return items
}

func (a *App) viewWizardTopics() string {
	s := a.renderHeader("copy offsets: choose topics") + "\n\n"
	s += "Source: " + a.wizardSourceLabel + "   Target: " + a.wizardTargetInput.Value() + "\n\n"

	if a.wizardLoading {
		s += a.spinner.View() + " Loading topics...\n"
		return s
	}

	s += a.wizardTopicList.View()
	s += renderError(a.err)
	s += renderFooter("space: toggle   a: toggle all   enter: continue   esc: cancel")
	return s
}
