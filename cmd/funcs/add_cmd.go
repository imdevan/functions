package main

import (
	"errors"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/funcs/internal/adapters/tty"
	"github.com/funcs/internal/alias"
	"github.com/funcs/internal/config"
	"github.com/funcs/internal/domain"
	"github.com/funcs/internal/flags"
	"github.com/funcs/internal/ui"
)

type addOptions struct {
	configPath  string
	global      bool
	lib         bool
	script      bool
	aliasName   string
	description string
	interactive bool
	editor      bool
	noEditor    bool
	force       bool
}

// @docs-command:
//
// name: add
// description:
//
//	Create a new function file from its type's template and open it in your editor.
//	Scripts (default) go to scripts/ and get an alias in scripts/aliases, globals go to
//	global/ and are sourced from the index file, libs go to lib/.
//
// example:
//
//	```bash
//	funcs add deploy            # ~/.functions/scripts/deploy.zsh + alias deploy
//	funcs add greet -g          # ~/.functions/global/greet.zsh, sourced in index
//	funcs add strings -l        # ~/.functions/lib/strings.zsh
//	funcs add -i                # interactive form
//	```
func newAddCmd() *cobra.Command {
	opts := &addOptions{}
	cmd := &cobra.Command{
		Use:   "add [name]",
		Short: "Create a new script, global, or lib function",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Flags/args are valid at this point; don't print usage for runtime errors.
			cmd.SilenceUsage = true
			return runAdd(cmd, args, opts)
		},
	}

	flags.Set(cmd, &opts.configPath, "config", "c", "config file path")
	flags.Set(cmd, &opts.global, "global", "g", "create a global function (sourced in index)")
	flags.Set(cmd, &opts.lib, "lib", "l", "create a lib function")
	flags.Set(cmd, &opts.script, "script", "s", "create a script (aliased in scripts/aliases)")
	flags.Set(cmd, &opts.aliasName, "alias", "a", "alias name (scripts default to the script name)")
	flags.Set(cmd, &opts.description, "description", "d", "function description")
	flags.Set(cmd, &opts.interactive, "interactive", "i", "fill in details with an interactive form")
	flags.Set(cmd, &opts.editor, "editor", "e", "open the created file in your editor")
	flags.Set(cmd, &opts.noEditor, "no-editor", "n", "do not open the created file in your editor")
	flags.Set(cmd, &opts.force, "force", "f", "overwrite an existing function file")

	cmd.MarkFlagsMutuallyExclusive("global", "lib", "script")
	cmd.MarkFlagsMutuallyExclusive("editor", "no-editor")

	return cmd
}

// newFunctionManager returns a manager rooted at the configured functions dir
// with the function templates loaded (user templates override built-ins).
func newFunctionManager(cfg domain.Config) (*alias.Manager, error) {
	templates, err := functionTemplates()
	if err != nil {
		return nil, err
	}
	return alias.NewManagerWithDir(
		cfg.ResolvedFunctionsDir(),
		cfg.ResolvedAliasFile(),
		cfg.Shell,
		cfg.FunctionAlias,
		cfg.InteractiveAlias,
		cfg.IndexFolders,
	).WithTemplates(templates), nil
}

func (o *addOptions) flagType() (domain.FunctionType, bool) {
	switch {
	case o.global:
		return domain.TypeGlobal, true
	case o.lib:
		return domain.TypeLib, true
	case o.script:
		return domain.TypeScript, true
	}
	return "", false
}

func runAdd(cmd *cobra.Command, args []string, opts *addOptions) error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}
	cfg := config.Load(cwd, opts.configPath)
	theme := ui.ThemeFromConfig(cfg)
	manager, err := newFunctionManager(cfg)
	if err != nil {
		return err
	}

	fnType, ok := opts.flagType()
	if !ok {
		fnType, err = domain.ParseFunctionType(cfg.DefaultFuncType)
		if err != nil {
			return fmt.Errorf("default_func_type: %w", err)
		}
	}

	values := ui.FunctionFormValues{Type: fnType, Description: opts.description}
	if len(args) == 1 {
		values.Name = args[0]
	}

	if opts.interactive || cfg.DefaultInteractive || values.Name == "" {
		values, err = ui.RunFunctionForm(theme, values, tty.GetProgramOptions(tea.WithoutSignalHandler())...)
		if errors.Is(err, ui.ErrFormCancelled) {
			cmd.Println(ui.CanceledMessage(theme, "Add"))
			return nil
		}
		if err != nil {
			return err
		}
	}

	target := manager.FunctionPath(values.Type, values.Name)
	if _, err := os.Stat(target); err == nil && !opts.force {
		return fmt.Errorf("%s already exists at %s (use --force to overwrite, or `%s open %s`)", values.Name, target, name, values.Name)
	}

	if err := manager.Add(domain.Alias{
		Name:        values.Name,
		Type:        values.Type,
		Description: values.Description,
		AliasName:   opts.aliasName,
	}); err != nil {
		return err
	}

	fmt.Println(ui.SuccessMessage(theme, "created", fmt.Sprintf("[%s] %s → %s", values.Type.Label(), values.Name, target), false))

	if (cfg.OpenInEditor || opts.editor) && !opts.noEditor {
		return openEditor(cfg.Editor, target, 0)
	}
	return nil
}
