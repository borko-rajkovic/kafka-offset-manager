package ui

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// groupItem is a consumer group entry shown in list.Model via the default delegate.
type groupItem struct {
	name  string
	state string
}

func (i groupItem) Title() string       { return i.name }
func (i groupItem) Description() string { return "state: " + i.state }
func (i groupItem) FilterValue() string { return i.name }

// modeItem is one entry in the copy-mode selection list.
type modeItem struct {
	title string
	desc  string
}

func (i modeItem) Title() string       { return i.title }
func (i modeItem) Description() string { return i.desc }
func (i modeItem) FilterValue() string { return i.title }

// topicItem is a checkbox entry in the topic multi-select list. hasSource
// marks whether the current source (a group or file) has any committed
// offset for this topic; topics without one can still be selected, but
// only reset-to-earliest/reset-to-latest can act on their partitions since
// copy/shift need a source offset to work from.
type topicItem struct {
	name      string
	selected  bool
	hasSource bool
}

func (i topicItem) FilterValue() string { return i.name }

// topicDelegate renders topicItem with a checkbox, since it needs different
// rendering than list.DefaultDelegate provides.
type topicDelegate struct{}

func (topicDelegate) Height() int                             { return 1 }
func (topicDelegate) Spacing() int                            { return 0 }
func (topicDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (topicDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(topicItem)
	if !ok {
		return
	}

	checkbox := "[ ]"
	if item.selected {
		checkbox = "[x]"
	}
	line := fmt.Sprintf("%s %s", checkbox, item.name)
	if !item.hasSource {
		line += subtitleStyle.Render(" (no source offsets, reset modes only)")
	}

	if index == m.Index() {
		fmt.Fprint(w, cursorStyle.Render("> ")+line)
	} else {
		fmt.Fprint(w, "  "+line)
	}
}

// sortTopicItems orders topicItems with selected ones first, each group
// alphabetical — so ticking a topic moves it to the top and the two groups
// stay easy to scan instead of hunting through the full alphabetical list
// for what's already checked.
func sortTopicItems(items []list.Item) {
	sort.SliceStable(items, func(i, j int) bool {
		ti, okI := items[i].(topicItem)
		tj, okJ := items[j].(topicItem)
		if !okI || !okJ {
			return false
		}
		if ti.selected != tj.selected {
			return ti.selected
		}
		return ti.name < tj.name
	})
}

// selectTopicItemByName re-selects the list's cursor onto the item with the
// given name — used after sortTopicItems reorders things, so the keyboard
// cursor follows the item the user just acted on instead of landing on
// whatever happens to now occupy its old row.
func selectTopicItemByName(l *list.Model, name string) {
	for i, it := range l.Items() {
		if ti, ok := it.(topicItem); ok && ti.name == name {
			l.Select(i)
			return
		}
	}
}

func selectedTopicNames(items []list.Item) []string {
	var names []string
	for _, it := range items {
		if ti, ok := it.(topicItem); ok && ti.selected {
			names = append(names, ti.name)
		}
	}
	return names
}

func joinNames(names []string, max int) string {
	if len(names) == 0 {
		return "(none selected)"
	}
	if len(names) <= max {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s, ... (+%d more)", strings.Join(names[:max], ", "), len(names)-max)
}
