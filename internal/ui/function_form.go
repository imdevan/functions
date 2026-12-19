package ui

import (
	"errors"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"

	al "github.com/funcs/internal/alias"
	"github.com/funcs/internal/domain"
)

// ErrFormCancelled is returned when the user exits a form without submitting.
var ErrFormCancelled = errors.New("form cancelled")

// FunctionFormValues holds the values collected by the add function form.
type FunctionFormValues struct {
	Name        string
	Type        domain.FunctionType
	Description string
}

// RunFunctionForm runs an inline form asking for a function name, its type
// (horizontal select), and an optional description. initial pre-fills the
// fields. Returns ErrFormCancelled if the user aborts.
func RunFunctionForm(theme Theme, initial FunctionFormValues, opts ...tea.ProgramOption) (FunctionFormValues, error) {
	values := initial
	form := newFunctionForm(theme, &values).WithProgramOptions(opts...)

	if err := form.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return initial, ErrFormCancelled
		}
		return initial, err
	}
	return values.trimmed(), nil
}

// newFunctionForm builds the add function form bound to values.
func newFunctionForm(theme Theme, values *FunctionFormValues) *huh.Form {
	if values.Type == "" {
		values.Type = domain.TypeScript
	}

	options := make([]huh.Option[domain.FunctionType], 0, len(domain.FileTypes))
	for _, t := range domain.FileTypes {
		options = append(options, huh.NewOption(t.Label(), t))
	}

	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Name").
				Description("Function or script name").
				Value(&values.Name).
				Validate(validateFunctionName),
			huh.NewSelect[domain.FunctionType]().
				Title("Type").
				Description("←/→ to change").
				Options(options...).
				Inline(true).
				Value(&values.Type),
			huh.NewInput().
				Title("Description (optional)").
				Value(&values.Description),
		).Title("Add Function"),
	).WithTheme(functionFormTheme(theme))
}

func (v FunctionFormValues) trimmed() FunctionFormValues {
	v.Name = strings.TrimSpace(v.Name)
	v.Description = strings.TrimSpace(v.Description)
	return v
}

// FunctionFormModel is the add function form as a model that can be shown
// inside another program (e.g. as a modal over the interactive list).
// esc or ctrl+c cancels.
type FunctionFormModel struct {
	form   *huh.Form
	values *FunctionFormValues
	theme  Theme
	width  int
}

// NewFunctionFormModel creates an embeddable add function form pre-filled
// with initial.
func NewFunctionFormModel(theme Theme, initial FunctionFormValues) FunctionFormModel {
	values := initial
	form := newFunctionForm(theme, &values).WithShowHelp(true)
	// Embedded: do not quit the host program on submit/cancel.
	form.SubmitCmd = nil
	form.CancelCmd = nil
	m := FunctionFormModel{form: form, values: &values, theme: theme, width: 60}
	m.form = m.form.WithWidth(m.innerWidth())
	return m
}

func (m FunctionFormModel) innerWidth() int { return max(m.width-6, 30) }

// Init focuses the first field.
func (m FunctionFormModel) Init() tea.Cmd { return m.form.Init() }

// Update forwards input to the form; esc cancels.
func (m FunctionFormModel) Update(msg tea.Msg) (FunctionFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = min(max(msg.Width*3/4, 50), 100)
		m.form = m.form.WithWidth(m.innerWidth())
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "esc" {
			m.form.State = huh.StateAborted
			return m, nil
		}
	}
	updated, cmd := m.form.Update(msg)
	if f, ok := updated.(*huh.Form); ok {
		m.form = f
	}
	return m, cmd
}

// IsCompleted reports whether the form was submitted.
func (m FunctionFormModel) IsCompleted() bool { return m.form.State == huh.StateCompleted }

// IsCancelled reports whether the form was cancelled.
func (m FunctionFormModel) IsCancelled() bool { return m.form.State == huh.StateAborted }

// Values returns the submitted values, trimmed.
func (m FunctionFormModel) Values() FunctionFormValues { return m.values.trimmed() }

// View renders the form in a bordered box.
func (m FunctionFormModel) View() string {
	if m.IsCompleted() || m.IsCancelled() {
		return ""
	}
	help := lipgloss.NewStyle().Foreground(m.theme.Muted).Render("esc: cancel")
	return lipgloss.NewStyle().
		Padding(1, 2).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.Border).
		Render(strings.TrimRight(m.form.View(), "\n") + "\n\n" + help)
}

func validateFunctionName(value string) error {
	value = strings.TrimSpace(value)
	switch {
	case value == "":
		return errors.New("name cannot be empty")
	case !al.IsValidAlias(value):
		return errors.New("name must contain only alphanumeric characters, hyphens, and underscores")
	case al.IsReservedKeyword(value):
		return errors.New("name cannot be a shell reserved keyword")
	}
	return nil
}

func functionFormTheme(theme Theme) *huh.Theme {
	t := huh.ThemeBase()
	t.Form.Base = lipgloss.NewStyle()
	t.Group.Title = lipgloss.NewStyle().Bold(true).Foreground(theme.Headings).MarginBottom(1)

	t.Focused.Base = lipgloss.NewStyle().
		PaddingLeft(1).
		BorderStyle(lipgloss.ThickBorder()).
		BorderLeft(true).
		BorderForeground(theme.Secondary)
	t.Focused.Title = lipgloss.NewStyle().Bold(true).Foreground(theme.Secondary)
	t.Focused.Description = lipgloss.NewStyle().Foreground(theme.Muted)
	t.Focused.ErrorIndicator = lipgloss.NewStyle().Foreground(theme.Error).SetString(" *")
	t.Focused.ErrorMessage = lipgloss.NewStyle().Foreground(theme.Error)
	t.Focused.SelectedOption = lipgloss.NewStyle().Foreground(theme.Primary).Bold(true)
	t.Focused.TextInput.Prompt = lipgloss.NewStyle().Foreground(theme.Secondary)
	t.Focused.TextInput.Cursor = lipgloss.NewStyle().Foreground(theme.Secondary)
	t.Focused.TextInput.Placeholder = lipgloss.NewStyle().Foreground(theme.Muted)
	t.Focused.NextIndicator = lipgloss.NewStyle().Foreground(theme.Secondary).MarginLeft(1).SetString("→")
	t.Focused.PrevIndicator = lipgloss.NewStyle().Foreground(theme.Secondary).MarginRight(1).SetString("←")

	t.Blurred = t.Focused
	t.Blurred.Base = t.Focused.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.Title = lipgloss.NewStyle().Bold(true).Foreground(theme.Text)
	t.Blurred.SelectedOption = lipgloss.NewStyle().Foreground(theme.Text)
	t.Blurred.NextIndicator = lipgloss.NewStyle()
	t.Blurred.PrevIndicator = lipgloss.NewStyle()

	t.Help.ShortKey = lipgloss.NewStyle().Foreground(theme.Muted)
	t.Help.ShortDesc = lipgloss.NewStyle().Foreground(theme.Muted)
	t.Help.ShortSeparator = lipgloss.NewStyle().Foreground(theme.Border)
	return t
}
