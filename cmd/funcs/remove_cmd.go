package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/funcs/internal/adapters/tty"
	"github.com/funcs/internal/alias"
	"github.com/funcs/internal/config"
	"github.com/funcs/internal/domain"
	"github.com/funcs/internal/flags"
	"github.com/funcs/internal/ui"
)

type removeOptions struct {
	configPath string
	force      bool
}

// @docs-command:
//
// name: remove
// description:
//
//	Remove a global, lib, script, or alias and update the barrels: source lines
//	for the file are removed from the index and aliases pointing to it are
//	removed from scripts/aliases.
//
// example:
//
//	```bash
//	funcs remove deploy       # asks for confirmation
//	funcs rm deploy -f        # no confirmation
//	```
func newRemoveCmd() *cobra.Command {
	opts := &removeOptions{}
	cmd := &cobra.Command{
		Use:     "remove <name>",
		Aliases: []string{"rm", "delete"},
		Short:   "Remove a function, script, or alias and update the barrels",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			return runRemove(cmd, args[0], opts)
		},
	}

	flags.Set(cmd, &opts.configPath, "config", "c", "config file path")
	flags.Set(cmd, &opts.force, "force", "f", "skip confirmation")

	return cmd
}

func runRemove(cmd *cobra.Command, name string, opts *removeOptions) error {
	cwd, _ := os.Getwd()
	cfg := config.Load(cwd, opts.configPath)
	theme := ui.ThemeFromConfig(cfg)
	manager, err := newFunctionManager(cfg)
	if err != nil {
		return err
	}

	item, err := manager.Get(name)
	if errors.Is(err, alias.ErrAliasNotFound) {
		return fmt.Errorf("'%s' not found", name)
	}
	if err != nil {
		return err
	}

	if !opts.force && cfg.ConfirmDelete {
		confirmed, err := confirmRemove(theme, item)
		if err != nil {
			return err
		}
		if !confirmed {
			cmd.Println(ui.CanceledMessage(theme, "Remove"))
			return nil
		}
	}

	result, err := manager.Remove(name)
	if err != nil {
		return err
	}

	cmd.Println(ui.SuccessMessageWithTitle(theme, "Removed!", removeSummary(result, manager.FunctionsDir()), false))
	return nil
}

func confirmRemove(theme ui.Theme, item domain.Alias) (bool, error) {
	target := item.Value
	if item.Type.IsFile() {
		target = item.SourceFile
	}
	model := ui.NewConfirmationModel(
		"Remove "+typeLabel(item.Type),
		fmt.Sprintf("Remove %s '%s → %s'?", typeLabel(item.Type), item.Name, target),
		theme,
	).WithTitleColor(theme.Error)

	result, err := tea.NewProgram(model, tty.GetProgramOptions(tea.WithoutSignalHandler())...).Run()
	if err != nil {
		return false, err
	}
	confirm, ok := result.(ui.ConfirmationModel)
	return ok && confirm.ChoiceValue(), nil
}

func typeLabel(t domain.FunctionType) string {
	if t == "" {
		return domain.TypeAlias.Label()
	}
	return t.Label()
}

// removeSummary describes what was removed, with paths relative to the functions dir.
func removeSummary(r alias.RemoveResult, functionsDir string) string {
	rel := func(path string) string {
		if p, err := filepath.Rel(functionsDir, path); err == nil && !strings.HasPrefix(p, "..") {
			return p
		}
		return path
	}

	lines := []string{fmt.Sprintf("[%s] %s", typeLabel(r.Item.Type), r.Item.Name)}
	if r.RemovedFile != "" {
		lines = append(lines, "deleted "+r.RemovedFile)
	}
	if r.IndexLines > 0 {
		lines = append(lines, fmt.Sprintf("removed %d source line(s) from %s", r.IndexLines, rel(r.IndexFile)))
	}
	if len(r.RemovedAliases) > 0 {
		lines = append(lines, fmt.Sprintf("removed alias %s from %s", strings.Join(r.RemovedAliases, ", "), rel(r.AliasFile)))
	}
	return strings.Join(lines, "\n")
}
