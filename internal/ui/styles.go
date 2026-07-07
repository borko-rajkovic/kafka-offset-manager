package ui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15")).
			Background(lipgloss.Color("62")).
			Padding(0, 1)

	subtitleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))

	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("196"))

	successStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("42"))

	warningStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("220"))

	warningStyleItalic = lipgloss.NewStyle().
				Bold(true).
				Italic(true).
				Foreground(lipgloss.Color("220"))

	helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))

	focusedInputStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))

	labelStyle = lipgloss.NewStyle().Bold(true)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(1, 2)

	activeConfigFile = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("235")).
				Background(lipgloss.Color("221"))
)

// renderHeader includes the connected cluster (once connected) in every
// screen's header, so it's always visible which environment — dev/test/prod
// — an action is about to run against.
func (a *App) renderHeader(title string) string {
	header := titleStyle.Render(" kafka-offset-manager ") + "  " + subtitleStyle.Render(title)
	if a.client != nil && a.activeConfigFilePath != "" {
		header += "\n" + activeConfigFile.Render("config: "+a.activeConfigFilePath)
	}
	return header
}

func renderError(err error) string {
	if err == nil {
		return ""
	}
	return errorStyle.Render("Error: "+err.Error()) + "\n"
}

func renderFooter(help string) string {
	return "\n" + helpStyle.Render(help)
}
