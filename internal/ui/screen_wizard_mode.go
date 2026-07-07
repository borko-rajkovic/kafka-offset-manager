package ui

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/borkorajkovic/kafka-offset-manager/internal/offsets"
)

const (
	modeTitleCopy          = "Copy"
	modeTitleShift         = "Shift"
	modeTitleResetEarliest = "Reset to earliest"
	modeTitleResetLatest   = "Reset to latest"
)

// resetModeList rebuilds the mode list for the current source. Copy/Shift
// need a source offset to work from, so they're only offered when the
// source actually has committed offsets for at least one partition;
// otherwise (e.g. the "insert new offsets directly" flow, or a brand-new/
// empty source group) only the reset modes make sense. Matching mode
// selection by title rather than list index avoids the list's cursor
// position leaking between separate wizard runs.
func (a *App) resetModeList() {
	var items []list.Item
	if len(a.wizardSourceOffsets) > 0 {
		items = append(items,
			modeItem{title: modeTitleCopy, desc: "commit the source offsets as-is"},
			modeItem{title: modeTitleShift, desc: "shift the source offsets by +/-N"},
		)
	}
	items = append(items,
		modeItem{title: modeTitleResetEarliest, desc: "use each partition's earliest offset (works even with no source offset)"},
		modeItem{title: modeTitleResetLatest, desc: "use each partition's latest/log-end offset (works even with no source offset)"},
	)
	a.wizardModeList.SetItems(items)
	a.wizardModeList.Select(0)
}

func (a *App) updateWizardMode(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "enter":
			item, ok := a.wizardModeList.SelectedItem().(modeItem)
			if !ok {
				return a, nil
			}
			switch item.title {
			case modeTitleCopy:
				a.wizardMode = offsets.ModeCopy
			case modeTitleShift:
				a.wizardMode = offsets.ModeShift
			case modeTitleResetEarliest:
				a.wizardMode = offsets.ModeResetEarliest
			case modeTitleResetLatest:
				a.wizardMode = offsets.ModeResetLatest
			}

			if a.wizardMode == offsets.ModeShift {
				a.wizardShiftInput.SetValue("")
				a.wizardShiftInput.Focus()
				a.err = nil
				a.screen = screenWizardShift
				return a, nil
			}

			a.wizardShiftAmount = 0
			a.err = nil
			a.planLoading = true
			a.screen = screenPlan
			return a, a.startComputePlan()
		case "esc":
			a.screen = screenWizardTopics
			return a, nil
		}
	}

	var cmd tea.Cmd
	a.wizardModeList, cmd = a.wizardModeList.Update(msg)
	return a, cmd
}

func (a *App) viewWizardMode() string {
	s := a.renderHeader("copy offsets: choose mode") + "\n\n"
	s += "Source: " + a.wizardSourceLabel + "   Target: " + a.wizardTargetInput.Value() + "\n\n"
	s += a.wizardModeList.View()
	s += renderError(a.err)
	s += renderFooter("enter: continue   esc: back")
	return s
}

// startComputePlan kicks off the async plan calculation shared by the
// "shift amount" step and the mode-selection step (for non-shift modes).
func (a *App) startComputePlan() tea.Cmd {
	return computePlanCmd(
		a.client,
		a.wizardSourceOffsets,
		a.wizardTargetInput.Value(),
		selectedTopicNames(a.wizardTopicList.Items()),
		a.wizardMode,
		a.wizardShiftAmount,
	)
}
