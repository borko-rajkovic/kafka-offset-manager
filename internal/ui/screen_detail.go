package ui

import (
	"fmt"
	"sort"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
)

func (a *App) updateGroupDetail(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case groupDetailLoadedMsg:
		a.detailLoading = false
		if msg.err != nil {
			a.err = msg.err
			return a, nil
		}
		a.err = nil
		a.detailCommitted = msg.committed
		a.detailPartitions = msg.partitions

		sortedPartitions := msg.partitions
		sort.Slice(sortedPartitions, func(i, j int) bool {
			if sortedPartitions[i].Topic != sortedPartitions[j].Topic {
				return sortedPartitions[i].Topic < sortedPartitions[j].Topic
			}
			return sortedPartitions[i].Partition < sortedPartitions[j].Partition
		})

		missing := 0
		rows := make([]table.Row, 0, len(sortedPartitions))
		for _, tp := range sortedPartitions {
			committedStr := "not set"
			lag := "-"
			if committed, ok := msg.committed[tp]; ok {
				committedStr = fmt.Sprintf("%d", committed)
				if latest, ok := msg.latest[tp]; ok {
					lag = fmt.Sprintf("%d", latest-committed)
				}
			} else {
				missing++
			}

			latestStr := "-"
			if latest, ok := msg.latest[tp]; ok {
				latestStr = fmt.Sprintf("%d", latest)
			}

			rows = append(rows, table.Row{
				tp.Topic,
				fmt.Sprintf("%d", tp.Partition),
				committedStr,
				latestStr,
				lag,
			})
		}
		a.detailTable.SetRows(rows)
		if missing > 0 {
			a.status = fmt.Sprintf("%d partition(s) have no committed offset yet", missing)
		} else {
			a.status = ""
		}
		return a, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "e":
			if len(a.detailCommitted) == 0 {
				a.err = fmt.Errorf("no offsets to export")
				return a, nil
			}
			a.exportEntries = committedToEntries(a.detailCommitted)
			a.exportGroup = a.detailGroup
			a.exportReturnTo = screenGroupDetail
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
	a.detailTable, cmd = a.detailTable.Update(msg)
	return a, cmd
}

func (a *App) viewGroupDetail() string {
	s := a.renderHeader("group: "+a.detailGroup) + "\n\n"
	if a.detailLoading {
		s += a.spinner.View() + " Loading offsets...\n"
	}
	s += renderError(a.err)
	if a.status != "" {
		s += subtitleStyle.Render(a.status) + "\n"
	}
	s += a.detailTable.View() + "\n"
	if row := a.detailTable.SelectedRow(); row != nil {
		s += subtitleStyle.Render("Topic: "+row[0]) + "\n"
	}
	s += renderFooter("e: export offsets to file   b/esc: back to group list")
	return s
}
