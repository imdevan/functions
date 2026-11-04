package ui

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
)

// RunRemovalPrompt asks which of the given references to remove using an
// inline multi-select with every option preselected. It returns the indexes
// of the selected options, or ErrFormCancelled if the user aborts.
func RunRemovalPrompt(theme Theme, title, description string, options []string, opts ...tea.ProgramOption) ([]int, error) {
	huhOptions := make([]huh.Option[int], len(options))
	selected := make([]int, len(options))
	for i, label := range options {
		huhOptions[i] = huh.NewOption(label, i).Selected(true)
		selected[i] = i
	}

	height := len(options) + 2
	if height > 15 {
		height = 15
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[int]().
				Title(title).
				Description(description).
				Options(huhOptions...).
				Height(height).
				Value(&selected),
		),
	).
		WithTheme(functionFormTheme(theme)).
		WithProgramOptions(opts...)

	if err := form.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return nil, ErrFormCancelled
		}
		return nil, err
	}
	return selected, nil
}
