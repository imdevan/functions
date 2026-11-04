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
	"github.com/funcs/internal/flags"
	"github.com/funcs/internal/ui"
)

type syncOptions struct {
	configPath string
	yes        bool
	dryRun     bool
}

// removalPrompt asks which stale references to remove; replaced in tests.
var removalPrompt = func(theme ui.Theme, options []string) ([]int, error) {
	return ui.RunRemovalPrompt(theme,
		"Remove references to removed files?",
		"Unselect anything you want to keep",
		options,
		tty.GetProgramOptions(tea.WithoutSignalHandler())...,
	)
}

// @docs-command:
//
// name: sync
// description:
//
//	Bring the barrels in line with the files in the functions dir: source
//	globals and scripts/aliases in the index, add an alias for every script
//	that has none, and (after confirmation) remove index lines and aliases
//	that point to files that no longer exist.
//
// example:
//
//	```bash
//	funcs sync            # prompt before removing stale references
//	funcs sync --dry-run  # show what would change
//	funcs sync -y         # apply everything without prompting
//	```
func newSyncCmd() *cobra.Command {
	opts := &syncOptions{}
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Update the index and script aliases to match the functions dir",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			return runSync(cmd, opts)
		},
	}

	flags.Set(cmd, &opts.configPath, "config", "c", "config file path")
	flags.Set(cmd, &opts.yes, "yes", "y", "remove stale references without prompting")
	flags.Set(cmd, &opts.dryRun, "dry-run", "n", "show changes without applying them")
	return cmd
}

func runSync(cmd *cobra.Command, opts *syncOptions) error {
	cwd, _ := os.Getwd()
	cfg := config.Load(cwd, opts.configPath)
	theme := ui.ThemeFromConfig(cfg)
	manager, err := newFunctionManager(cfg)
	if err != nil {
		return err
	}

	plan, err := manager.PlanSync()
	if err != nil {
		return err
	}
	rel := relTo(manager.FunctionsDir())
	out := cmd.OutOrStdout()

	for _, path := range plan.Conflicts {
		fmt.Fprintf(out, "skipped alias for %s: alias name already in use\n", rel(path))
	}
	if plan.IsEmpty() {
		fmt.Fprintln(out, ui.SuccessMessageWithTitle(theme, "Already in sync!", rel(manager.FunctionsDir()), false))
		return nil
	}

	if opts.dryRun {
		fmt.Fprintln(out, "Dry run, no changes made:")
		fmt.Fprintln(out, planSummary(plan, rel))
		return nil
	}

	removeSources, removeAliases, err := chooseRemovals(cmd, theme, plan, rel, opts.yes)
	if errors.Is(err, ui.ErrFormCancelled) {
		cmd.Println(ui.CanceledMessage(theme, "Sync"))
		return nil
	}
	if err != nil {
		return err
	}

	if err := manager.ApplySync(plan, removeSources, removeAliases); err != nil {
		return err
	}

	applied := plan
	applied.StaleSources = removeSources
	applied.StaleAliases = applied.StaleAliases[:0]
	for _, a := range plan.StaleAliases {
		for _, name := range removeAliases {
			if a.Name == name {
				applied.StaleAliases = append(applied.StaleAliases, a)
			}
		}
	}
	if applied.IsEmpty() {
		fmt.Fprintln(out, "No changes made.")
		return nil
	}
	fmt.Fprintln(out, ui.SuccessMessageWithTitle(theme, "Synced!", planSummary(applied, rel), false))
	return nil
}

// chooseRemovals decides which stale references to remove: all with --yes,
// otherwise the ones the user selects in a single prompt.
func chooseRemovals(cmd *cobra.Command, theme ui.Theme, plan alias.SyncPlan, rel func(string) string, yes bool) ([]alias.StaleSource, []string, error) {
	var allAliases []string
	for _, a := range plan.StaleAliases {
		allAliases = append(allAliases, a.Name)
	}
	total := len(plan.StaleSources) + len(plan.StaleAliases)
	if total == 0 || yes {
		return plan.StaleSources, allAliases, nil
	}

	options := make([]string, 0, total)
	for _, s := range plan.StaleSources {
		options = append(options, fmt.Sprintf("%s: %s", filepath.Base(plan.IndexFile), strings.TrimSpace(s.Text)))
	}
	for _, a := range plan.StaleAliases {
		options = append(options, fmt.Sprintf("alias %s → %s", a.Name, a.Value))
	}

	selected, err := removalPrompt(theme, options)
	if err != nil {
		return nil, nil, err
	}

	var sources []alias.StaleSource
	var aliases []string
	for _, i := range selected {
		if i < len(plan.StaleSources) {
			sources = append(sources, plan.StaleSources[i])
		} else if j := i - len(plan.StaleSources); j < len(plan.StaleAliases) {
			aliases = append(aliases, plan.StaleAliases[j].Name)
		}
	}
	return sources, aliases, nil
}

func planSummary(plan alias.SyncPlan, rel func(string) string) string {
	index := rel(plan.IndexFile)
	var lines []string
	for _, path := range plan.MissingSources {
		lines = append(lines, fmt.Sprintf("+ source %s in %s", rel(path), index))
	}
	for _, s := range plan.StaleSources {
		lines = append(lines, fmt.Sprintf("- %s from %s (missing %s)", strings.TrimSpace(s.Text), index, rel(s.Path)))
	}
	for _, a := range plan.MissingAliases {
		lines = append(lines, fmt.Sprintf("+ alias %s → %s", a.Name, rel(a.Value)))
	}
	for _, a := range plan.StaleAliases {
		lines = append(lines, fmt.Sprintf("- alias %s → %s", a.Name, a.Value))
	}
	return strings.Join(lines, "\n")
}

func relTo(dir string) func(string) string {
	return func(path string) string {
		if p, err := filepath.Rel(dir, path); err == nil && !strings.HasPrefix(p, "..") && p != "." {
			return p
		}
		return path
	}
}
