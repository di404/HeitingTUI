package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// confirmDialog asks a yes/no question before an action that is hard to undo.
// It starts on 否, so enter pressed out of habit does nothing.
type confirmDialog struct {
	title string
	yes   bool
	onYes func() tea.Cmd
}

// ask opens a dialog with title over the current screen; onYes runs only if
// the user chooses 是.
func (m *Model) ask(title string, onYes func() tea.Cmd) {
	m.confirm = &confirmDialog{title: title, onYes: onYes}
}

func (m *Model) handleConfirmKey(msg tea.KeyMsg) tea.Cmd {
	dialog := m.confirm
	switch msg.String() {
	case "left", "h", "right", "l", "tab", "shift+tab":
		dialog.yes = !dialog.yes
	case "esc", "n", "q":
		m.confirm = nil
	case "y":
		dialog.yes = true
		fallthrough
	case "enter", " ":
		m.confirm = nil
		if dialog.yes {
			return dialog.onYes()
		}
	}
	return nil
}

var (
	buttonStyle         = lipgloss.NewStyle().Width(8).Align(lipgloss.Center).Foreground(dimColor)
	selectedButtonStyle = buttonStyle.Foreground(lipgloss.Color("#FFFFFF")).Background(accentColor).Bold(true)
)

func (d *confirmDialog) view() string {
	no, yes := selectedButtonStyle, buttonStyle
	if d.yes {
		no, yes = buttonStyle, selectedButtonStyle
	}
	buttons := no.Render("否") + "    " + yes.Render("是")
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accentColor).
		Padding(1, 4).
		Align(lipgloss.Center).
		Render(titleStyle.Render(d.title) + "\n\n" + buttons)
}
