package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
)

func (a *App) updatePlan(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case planComputedMsg:
		a.planLoading = false
		if msg.err != nil {
			a.err = msg.err
			return a, nil
		}
		a.err = nil
		a.plan = msg.changes
		a.planSkipped = msg.skipped

		rows := make([]table.Row, len(msg.changes))
		for i, c := range msg.changes {
			rows[i] = table.Row{
				c.Topic,
				fmt.Sprintf("%d", c.Partition),
				fmt.Sprintf("%d", c.SourceOffset),
				offsetStr(c.CurrentTarget),
				fmt.Sprintf("%d", c.NewOffset),
			}
		}
		a.planTable.SetRows(rows)
		return a, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "x":
			if len(a.plan) == 0 {
				a.err = fmt.Errorf("nothing to apply")
				return a, nil
			}
			a.err = nil
			a.applyIndex = 0
			a.applyFailed = 0
			a.applyErrors = nil
			a.screen = screenApplying
			return a, tea.Batch(a.progress.SetPercent(0), commitOneCmd(a.client, a.wizardTargetInput.Value(), a.plan[0], 0))
		case "s":
			if len(a.plan) == 0 {
				a.err = fmt.Errorf("nothing to save")
				return a, nil
			}
			a.exportEntries = changesToEntries(a.plan)
			a.exportGroup = a.wizardTargetInput.Value()
			a.exportReturnTo = screenPlan
			a.exportPathInput.SetValue("")
			a.exportPathInput.Focus()
			a.err = nil
			a.screen = screenExportPath
			return a, nil
		case "b", "esc":
			a.screen = screenGroupList
			return a, nil
		}
	}

	var cmd tea.Cmd
	a.planTable, cmd = a.planTable.Update(msg)
	return a, cmd
}

func (a *App) viewPlan() string {
	s := a.renderHeader("plan preview") + "\n\n"
	s += fmt.Sprintf("Source: %s   Target: %s   Mode: %s\n\n", a.wizardSourceLabel, a.wizardTargetInput.Value(), a.wizardMode)

	if a.planLoading {
		s += a.spinner.View() + " Computing plan...\n"
	}
	if a.status != "" {
		s += successStyle.Render(a.status) + "\n"
	}
	s += renderError(a.err)

	if !a.planLoading && len(a.plan) == 0 && len(a.planSkipped) == 0 {
		s += "No matching partitions found.\n"
	} else if !a.planLoading {
		s += a.planTable.View() + "\n"
		if row := a.planTable.SelectedRow(); row != nil {
			s += subtitleStyle.Render("Topic: "+row[0]) + "\n"
		}
		s += fmt.Sprintf("\n%d partition(s) planned.\n", len(a.plan))
	}

	if len(a.planSkipped) > 0 {
		s += errorStyle.Render(fmt.Sprintf(
			"%d partition(s) skipped (mode needs a source offset they don't have): %s\n",
			len(a.planSkipped), formatSkipped(a.planSkipped, 10),
		))
	}

	s += renderFooter("x: execute   s: save plan to file   b/esc: cancel")
	return s
}
