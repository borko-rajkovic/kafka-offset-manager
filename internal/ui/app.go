// Package ui implements the kafka-offset-manager Bubble Tea application: connect to
// a cluster, browse consumer groups, view/export their offsets, and
// copy/shift/reset offsets into a target group from either another group or
// a previously exported file.
package ui

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/borkorajkovic/kafka-offset-manager/internal/kafka"
	"github.com/borkorajkovic/kafka-offset-manager/internal/offsets"
)

// Screen identifies which view of the wizard is currently active.
type Screen int

const (
	screenConnect Screen = iota
	screenGroupList
	screenGroupDetail
	screenExportPath
	screenConfirmDelete
	screenWizardSourceFile
	screenWizardTargetChoice
	screenWizardTarget
	screenWizardTargetExisting
	screenWizardTopics
	screenWizardMode
	screenWizardShift
	screenPlan
	screenApplying
	screenDone
)

// App is the single root Bubble Tea model. All screens share this struct so
// state (the connected client, fetched groups, wizard selections) doesn't
// need to be threaded between separate sub-models.
type App struct {
	screen Screen
	width  int
	height int
	err    error
	status string

	client               *kafka.Client
	activeConfigFilePath string

	configFiles       []string
	configFilterInput textinput.Model
	configSelected    int
	connecting        bool
	spinner           spinner.Model

	groupList     list.Model
	loadingGroups bool

	detailGroup      string
	detailTable      table.Model
	detailCommitted  map[kafka.TopicPartition]int64
	detailPartitions []kafka.TopicPartition
	detailLoading    bool

	exportPathInput textinput.Model
	exportEntries   []offsets.Entry
	exportGroup     string
	exportReturnTo  Screen

	deleteGroupName  string
	deleteGroupState string
	deleting         bool

	wizardSourceIsFile     bool
	wizardSourceFileInput  textinput.Model
	wizardSourceOffsets    map[kafka.TopicPartition]int64
	wizardSourceLabel      string
	wizardTargetInput      textinput.Model
	wizardTargetChoiceList list.Model
	wizardTargetGroupList  list.Model
	wizardTopicList        list.Model
	wizardModeList         list.Model
	wizardShiftInput       textinput.Model
	wizardMode             offsets.Mode
	wizardShiftAmount      int64
	wizardLoading          bool

	plan        []offsets.Change
	planSkipped []kafka.TopicPartition
	planTable   table.Model
	planLoading bool

	applyIndex  int
	applyFailed int
	applyErrors []string
	progress    progress.Model

	helpOverlay  bool
	helpViewport viewport.Model
}

// NewApp builds the initial model
func NewApp() *App {
	configFilterInput := textinput.New()
	configFilterInput.Placeholder = "type to filter"
	configFilterInput.Focus()
	configFilterInput.CharLimit = 512
	configFilterInput.Width = 50

	sp := spinner.New()
	sp.Spinner = spinner.Dot

	prog := progress.New(progress.WithDefaultGradient())

	// DisableQuitKeybindings matters here: list.Model's default keymap binds
	// "q" and "esc" to tea.Quit. Every screen already gives "esc" (and, on
	// the group list, several other keys) its own meaning, and any key a
	// screen's switch doesn't return early on falls through to the list's
	// own Update — without this, that silently exits the whole program
	// instead of doing what the screen's footer says.
	groupList := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	groupList.Title = "Consumer Groups"
	groupList.SetShowHelp(false)
	groupList.DisableQuitKeybindings()

	topicList := list.New(nil, topicDelegate{}, 0, 0)
	topicList.Title = "Select topics"
	topicList.SetShowHelp(false)
	topicList.DisableQuitKeybindings()

	modeList := list.New([]list.Item{
		modeItem{title: "Copy", desc: "commit the source offsets as-is"},
		modeItem{title: "Shift", desc: "shift the source offsets by +/-N"},
		modeItem{title: "Reset to earliest", desc: "ignore source offsets, use each partition's earliest offset"},
		modeItem{title: "Reset to latest", desc: "ignore source offsets, use each partition's latest (log end) offset"},
	}, list.NewDefaultDelegate(), 0, 0)
	modeList.Title = "Select mode"
	modeList.SetShowHelp(false)
	modeList.DisableQuitKeybindings()

	detailTable := table.New(table.WithColumns([]table.Column{
		{Title: "Topic", Width: 30},
		{Title: "Partition", Width: 10},
		{Title: "Committed", Width: 12},
		{Title: "Latest", Width: 12},
		{Title: "Lag", Width: 10},
	}), table.WithFocused(true))

	planTable := table.New(table.WithColumns([]table.Column{
		{Title: "Topic", Width: 26},
		{Title: "Partition", Width: 10},
		{Title: "Source", Width: 12},
		{Title: "Target (before)", Width: 16},
		{Title: "Target (after)", Width: 16},
	}), table.WithFocused(true))

	sourceFileInput := textinput.New()
	sourceFileInput.Placeholder = "/path/to/exported-offsets.json"
	sourceFileInput.Width = 60
	sourceFileInput.ShowSuggestions = true

	targetInput := textinput.New()
	targetInput.Placeholder = "target-consumer-group"
	targetInput.Width = 40

	targetChoiceList := list.New([]list.Item{
		targetChoiceItem{title: "Choose existing group", desc: "commit into a consumer group that already exists"},
		targetChoiceItem{title: "Create new group", desc: "type a brand new group name — Kafka creates it on first commit"},
	}, list.NewDefaultDelegate(), 0, 0)
	targetChoiceList.Title = "Target group"
	targetChoiceList.SetShowHelp(false)
	targetChoiceList.DisableQuitKeybindings()

	targetGroupList := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	targetGroupList.Title = "Choose existing group"
	targetGroupList.SetShowHelp(false)
	targetGroupList.DisableQuitKeybindings()

	shiftInput := textinput.New()
	shiftInput.Placeholder = "+100 or -20"
	shiftInput.Width = 20

	exportPathInput := textinput.New()
	exportPathInput.Placeholder = "/path/to/offsets.json"
	exportPathInput.Width = 60
	exportPathInput.ShowSuggestions = true

	return &App{
		screen:                 screenConnect,
		connecting:             false,
		configFiles:            listPropertiesFiles(),
		configFilterInput:      configFilterInput,
		spinner:                sp,
		progress:               prog,
		groupList:              groupList,
		wizardTopicList:        topicList,
		wizardModeList:         modeList,
		wizardSourceFileInput:  sourceFileInput,
		wizardTargetInput:      targetInput,
		wizardTargetChoiceList: targetChoiceList,
		wizardTargetGroupList:  targetGroupList,
		wizardShiftInput:       shiftInput,
		detailTable:            detailTable,
		planTable:              planTable,
		exportPathInput:        exportPathInput,
		helpViewport:           viewport.New(0, 0),
	}
}

func (a *App) Init() tea.Cmd {
	cmds := []tea.Cmd{textinput.Blink, a.spinner.Tick}
	return tea.Batch(cmds...)
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		a.applySize()
		return a, nil

	case sourceGroupLoadedMsg:
		// Can arrive while the user is on any of the target-selection
		// screens (choice, new-name, existing-list) since loadSourceGroupCmd
		// fires as soon as "c" is pressed on the group list, concurrently
		// with the user still picking a target — handled globally so it's
		// never dropped depending on which of those screens is current.
		a.wizardLoading = false
		if msg.err != nil {
			a.err = msg.err
			return a, nil
		}
		a.err = nil
		a.wizardSourceOffsets = msg.offsets
		return a, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			if a.client != nil {
				a.client.Close()
			}
			return a, tea.Quit
		}
		if a.helpOverlay {
			switch msg.String() {
			case "esc", "?", "q":
				a.helpOverlay = false
				return a, nil
			}
			var cmd tea.Cmd
			a.helpViewport, cmd = a.helpViewport.Update(msg)
			return a, cmd
		}
		if msg.String() == "?" && !a.isFilteringList() {
			a.openHelp()
			return a, nil
		}
	}

	switch a.screen {
	case screenConnect:
		return a.updateConnect(msg)
	case screenGroupList:
		return a.updateGroupList(msg)
	case screenGroupDetail:
		return a.updateGroupDetail(msg)
	case screenExportPath:
		return a.updateExportPath(msg)
	case screenConfirmDelete:
		return a.updateConfirmDelete(msg)
	case screenWizardSourceFile:
		return a.updateWizardSourceFile(msg)
	case screenWizardTargetChoice:
		return a.updateWizardTargetChoice(msg)
	case screenWizardTarget:
		return a.updateWizardTarget(msg)
	case screenWizardTargetExisting:
		return a.updateWizardTargetExisting(msg)
	case screenWizardTopics:
		return a.updateWizardTopics(msg)
	case screenWizardMode:
		return a.updateWizardMode(msg)
	case screenWizardShift:
		return a.updateWizardShift(msg)
	case screenPlan:
		return a.updatePlan(msg)
	case screenApplying:
		return a.updateApplying(msg)
	case screenDone:
		return a.updateDone(msg)
	}

	return a, nil
}

func (a *App) View() string {
	if a.helpOverlay {
		return a.viewHelp()
	}

	switch a.screen {
	case screenConnect:
		return a.viewConnect()
	case screenGroupList:
		return a.viewGroupList()
	case screenGroupDetail:
		return a.viewGroupDetail()
	case screenExportPath:
		return a.viewExportPath()
	case screenConfirmDelete:
		return a.viewConfirmDelete()
	case screenWizardSourceFile:
		return a.viewWizardSourceFile()
	case screenWizardTargetChoice:
		return a.viewWizardTargetChoice()
	case screenWizardTarget:
		return a.viewWizardTarget()
	case screenWizardTargetExisting:
		return a.viewWizardTargetExisting()
	case screenWizardTopics:
		return a.viewWizardTopics()
	case screenWizardMode:
		return a.viewWizardMode()
	case screenWizardShift:
		return a.viewWizardShift()
	case screenPlan:
		return a.viewPlan()
	case screenApplying:
		return a.viewApplying()
	case screenDone:
		return a.viewDone()
	}
	return ""
}

func (a *App) applySize() {
	listHeight := a.height - 8
	if listHeight < 5 {
		listHeight = 5
	}
	a.groupList.SetSize(a.width, listHeight)
	a.wizardTopicList.SetSize(a.width, listHeight)
	a.wizardModeList.SetSize(a.width, listHeight)
	a.wizardTargetChoiceList.SetSize(a.width, listHeight)
	a.wizardTargetGroupList.SetSize(a.width, listHeight)
	a.detailTable.SetWidth(a.width)
	a.detailTable.SetHeight(listHeight)
	a.detailTable.SetColumns([]table.Column{
		{Title: "Topic", Width: topicColumnWidth(a.width, 10+12+12+10, 5, 20)},
		{Title: "Partition", Width: 10},
		{Title: "Committed", Width: 12},
		{Title: "Latest", Width: 12},
		{Title: "Lag", Width: 10},
	})
	a.planTable.SetWidth(a.width)
	a.planTable.SetHeight(listHeight)
	a.planTable.SetColumns([]table.Column{
		{Title: "Topic", Width: topicColumnWidth(a.width, 10+12+16+16, 5, 18)},
		{Title: "Partition", Width: 10},
		{Title: "Source", Width: 12},
		{Title: "Target (before)", Width: 16},
		{Title: "Target (after)", Width: 16},
	})
	a.progress.Width = a.width - 4
	if a.progress.Width < 10 {
		a.progress.Width = 10
	}

	a.helpViewport.Width = a.width
	helpHeight := a.height - 3
	if helpHeight < 3 {
		helpHeight = 3
	}
	a.helpViewport.Height = helpHeight
}

// topicColumnWidth sizes a table's Topic column to whatever space is left
// after its other columns, so long topic names truncate less as the
// terminal widens instead of staying stuck at a fixed width. otherColumns is
// the sum of the other columns' declared widths; numColumns is the total
// column count, needed to account for each cell's own left/right padding
// (bubbles/table's default Cell style is Padding(0, 1), i.e. 2 chars per
// column). Falls back to min on a too-narrow or not-yet-known terminal size.
func topicColumnWidth(totalWidth, otherColumns, numColumns, min int) int {
	w := totalWidth - otherColumns - 2*numColumns
	if w < min {
		return min
	}
	return w
}

// openHelp sizes the help viewport to the current window and loads the
// full command reference into it, scrolled to the top.
func (a *App) openHelp() {
	a.helpOverlay = true
	a.helpViewport.SetContent(helpText())
	a.helpViewport.GotoTop()
}

// isFilteringList reports whether the current screen's list is in its own
// text-filter mode, in which case "?" should be typed literally rather than
// hijacked to open the global help overlay.
func (a *App) isFilteringList() bool {
	switch a.screen {
	case screenGroupList:
		return a.groupList.SettingFilter()
	case screenWizardTopics:
		return a.wizardTopicList.SettingFilter()
	case screenWizardMode:
		return a.wizardModeList.SettingFilter()
	case screenWizardTargetChoice:
		return a.wizardTargetChoiceList.SettingFilter()
	case screenWizardTargetExisting:
		return a.wizardTargetGroupList.SettingFilter()
	}
	return false
}

// goToGroupList refreshes and switches to the group list screen.
func (a *App) goToGroupList() tea.Cmd {
	a.screen = screenGroupList
	a.err = nil
	a.loadingGroups = true
	return loadGroupsCmd(a.client)
}
