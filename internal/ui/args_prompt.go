package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ArgsPromptModel asks for the arguments to run a function with. The text
// is passed to the shell as typed, so quoting, globs, and $VARS work.
// enter submits (empty runs without arguments); esc cancels.
type ArgsPromptModel struct {
	name      string
	usage     string
	input     textinput.Model
	theme     Theme
	width     int
	completed bool
	cancelled bool
}

// NewArgsPromptModel creates a prompt for running name. usage is an
// optional hint (e.g. from a "# Usage:" comment).
func NewArgsPromptModel(theme Theme, name, usage string) ArgsPromptModel {
	input := textinput.New()
	input.Prompt = name + " "
	input.PromptStyle = lipgloss.NewStyle().Foreground(theme.Secondary).Bold(true)
	input.TextStyle = lipgloss.NewStyle().Foreground(theme.Text)
	input.PlaceholderStyle = lipgloss.NewStyle().Foreground(theme.Muted)
	input.Cursor.Style = lipgloss.NewStyle().Foreground(theme.Secondary)
	input.Placeholder = "arguments"
	if hint := usageArgs(name, usage); hint != "" {
		input.Placeholder = hint
	}
	input.Focus()
	return ArgsPromptModel{name: name, usage: usage, input: input, theme: theme, width: 60}
}

// usageArgs drops a leading command name from a usage line so it can be
// shown as the placeholder after the prompt.
func usageArgs(name, usage string) string {
	usage = strings.TrimSpace(usage)
	if rest, ok := strings.CutPrefix(usage, name); ok && (rest == "" || rest[0] == ' ') {
		return strings.TrimSpace(rest)
	}
	return usage
}

// Init starts the cursor blinking.
func (m ArgsPromptModel) Init() tea.Cmd { return textinput.Blink }

// Update handles input, submit, and cancel.
func (m ArgsPromptModel) Update(msg tea.Msg) (ArgsPromptModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = min(max(msg.Width*3/4, 40), 100)
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			m.completed = true
			return m, nil
		case "esc", "ctrl+c":
			m.cancelled = true
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// Args returns the entered arguments.
func (m ArgsPromptModel) Args() string { return strings.TrimSpace(m.input.Value()) }

// IsCompleted reports whether the prompt was submitted.
func (m ArgsPromptModel) IsCompleted() bool { return m.completed && !m.cancelled }

// IsCancelled reports whether the prompt was cancelled.
func (m ArgsPromptModel) IsCancelled() bool { return m.cancelled }

// View renders the prompt in a bordered box.
func (m ArgsPromptModel) View() string {
	if m.completed || m.cancelled {
		return ""
	}
	inner := max(m.width-4, 20)
	title := lipgloss.NewStyle().Bold(true).Foreground(m.theme.Headings).Render("Run " + m.name)
	lines := []string{title}
	if m.usage != "" {
		lines = append(lines, lipgloss.NewStyle().Foreground(m.theme.Muted).Render("usage: "+m.usage))
	}
	m.input.Width = max(inner-lipgloss.Width(m.input.Prompt)-3, 5)
	box := lipgloss.NewStyle().
		Padding(0, 1).
		Width(inner).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.Secondary).
		Render(m.input.View())
	help := lipgloss.NewStyle().Foreground(m.theme.Muted).Render("enter: run • esc: cancel • args are passed to the shell as typed")
	lines = append(lines, "", box, "", help)
	return lipgloss.NewStyle().
		Padding(1, 2).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.Border).
		Render(strings.Join(lines, "\n"))
}
