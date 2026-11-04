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
	if values.Type == "" {
		values.Type = domain.TypeScript
	}

	options := make([]huh.Option[domain.FunctionType], 0, len(domain.FileTypes))
	for _, t := range domain.FileTypes {
		options = append(options, huh.NewOption(t.Label(), t))
	}

	form := huh.NewForm(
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
	).
		WithTheme(functionFormTheme(theme)).
		WithProgramOptions(opts...)

	if err := form.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return initial, ErrFormCancelled
		}
		return initial, err
	}

	values.Name = strings.TrimSpace(values.Name)
	values.Description = strings.TrimSpace(values.Description)
	return values, nil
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
