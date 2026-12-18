package main

import (
	"errors"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/funcs/internal/adapters/tty"
	"github.com/funcs/internal/alias"
	"github.com/funcs/internal/domain"
	"github.com/funcs/internal/ui"
)

// runOpenOrCreate handles `funcs <name>`: an existing function, script, or
// alias is opened in the editor; a missing one can be created with `add`.
func runOpenOrCreate(cmd *cobra.Command, fnName string, opts *rootOptions, cfg domain.Config) error {
	manager, err := newFunctionManager(cfg)
	if err != nil {
		return err
	}

	item, err := manager.Get(fnName)
	if err == nil {
		target := item.SourceFile
		if target == "" {
			target = cfg.ResolvedAliasFile()
		}
		return openEditor(cfg.Editor, target, 0)
	}
	if !errors.Is(err, alias.ErrAliasNotFound) {
		return err
	}

	theme := ui.ThemeFromConfig(cfg)
	if !opts.yes {
		create, err := confirmCreate(theme, fnName, cfg.DefaultFuncType)
		if err != nil {
			return err
		}
		if !create {
			cmd.Println(ui.CanceledMessage(theme, "Create"))
			return nil
		}
	}

	return runAdd(cmd, []string{fnName}, &addOptions{configPath: opts.configPath})
}

func confirmCreate(theme ui.Theme, fnName, defaultType string) (bool, error) {
	label := defaultType
	if t, err := domain.ParseFunctionType(defaultType); err == nil {
		label = t.Label()
	}
	model := ui.NewConfirmationModel(
		"Not Found",
		fmt.Sprintf("'%s' does not exist. Create it as a %s?", fnName, label),
		theme,
	)
	result, err := tea.NewProgram(model, tty.GetProgramOptions(tea.WithoutSignalHandler())...).Run()
	if err != nil {
		return false, err
	}
	confirm, ok := result.(ui.ConfirmationModel)
	return ok && confirm.ChoiceValue(), nil
}
