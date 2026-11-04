package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/funcs/internal/config"
	"github.com/funcs/internal/domain"
	"github.com/funcs/internal/flags"
	"github.com/funcs/internal/ui"
	"github.com/funcs/internal/utils"
)

type ejectTemplatesOptions struct {
	force bool
}

// @docs-command:
//
// name: eject-templates
// description:
//
//	Copy the built-in function templates (script, global, lib) to
//	$XDG_CONFIG_HOME/funcs/templates so they can be edited.
//	Existing files are left untouched unless --force is passed.
//
// example:
//
//	```bash
//	funcs eject-templates            # eject all templates
//	funcs eject-templates script     # eject only the script template
//	funcs eject-templates --force    # overwrite previously ejected templates
//	```
func newEjectTemplatesCmd() *cobra.Command {
	opts := &ejectTemplatesOptions{}
	cmd := &cobra.Command{
		Use:       "eject-templates [type...]",
		Short:     "Copy built-in function templates to the config dir for editing",
		ValidArgs: []string{"script", "global", "lib"},
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			return runEjectTemplates(cmd, args, opts, utils.TemplatesDirGlobal())
		},
	}
	flags.Set(cmd, &opts.force, "force", "f", "overwrite templates that were already ejected")
	return cmd
}

func runEjectTemplates(cmd *cobra.Command, args []string, opts *ejectTemplatesOptions, dir string) error {
	types := domain.FileTypes
	if len(args) > 0 {
		types = nil
		seen := map[domain.FunctionType]bool{}
		for _, arg := range args {
			t, err := domain.ParseFunctionType(arg)
			if err != nil || arg == "" {
				return fmt.Errorf("invalid template %q (expected script, global, or lib)", arg)
			}
			if !seen[t] {
				seen[t] = true
				types = append(types, t)
			}
		}
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create templates dir: %w", err)
	}

	templates := functionTemplates()
	var written []string
	for _, t := range types {
		path := filepath.Join(dir, templateFileName(t))
		if _, err := os.Stat(path); err == nil && !opts.force {
			cmd.Printf("skipped %s (exists, use --force to overwrite)\n", path)
			continue
		}
		if err := os.WriteFile(path, []byte(templates[t]), 0o644); err != nil {
			return fmt.Errorf("failed to write %s: %w", path, err)
		}
		written = append(written, path)
	}

	if len(written) == 0 {
		cmd.Println("No templates written.")
		return nil
	}

	cwd, _ := os.Getwd()
	configPath, _ := cmd.Flags().GetString("config")
	theme := ui.ThemeFromConfig(config.Load(cwd, configPath))
	cmd.Println(ui.SuccessMessageWithTitle(theme, "Templates Exported!", strings.Join(written, "\n"), false))
	return nil
}
