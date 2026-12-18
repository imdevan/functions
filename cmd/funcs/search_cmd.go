package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"

	"github.com/funcs/internal/alias"
	"github.com/funcs/internal/config"
	"github.com/funcs/internal/domain"
	"github.com/funcs/internal/flags"
	"github.com/funcs/internal/ui"
)

type searchOptions struct {
	configPath  string
	interactive bool
}

func newSearchCmd() *cobra.Command {
	opts := &searchOptions{}
	cmd := &cobra.Command{
		Use:   "search [query]",
		Short: "Search functions and aliases",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, _ := os.Getwd()
			cfg := config.Load(cwd, opts.configPath)

			aliasManager := alias.NewManagerWithDir(cfg.ResolvedFunctionsDir(), cfg.ResolvedAliasFile(), cfg.Shell, cfg.FunctionAlias, cfg.InteractiveAlias, cfg.IndexFolders)

			if opts.interactive || len(args) == 0 {
				return runInteractive(cmd, &rootOptions{configPath: opts.configPath}, cfg)
			}

			aliases, err := aliasManager.Load()
			if err != nil {
				return err
			}

			matches := searchResults(aliases, aliasManager.Definitions, args[0])
			if len(matches) == 0 {
				cmd.Printf("No functions or aliases matching '%s' found\n", args[0])
				return nil
			}

			theme := ui.ThemeFromConfig(cfg)
			tagStyle := lipgloss.NewStyle().Foreground(theme.Tags).Bold(true)
			nameStyle := lipgloss.NewStyle().Foreground(theme.Headings).Bold(true)
			descStyle := lipgloss.NewStyle().Foreground(theme.Muted)

			for _, r := range matches {
				line := fmt.Sprintf("%-10s %s", tagStyle.Render("["+r.Type+"]"), nameStyle.Render(r.Name))
				if len(r.Aliases) > 0 {
					line += " " + descStyle.Render("(alias "+strings.Join(r.Aliases, ", ")+")")
				}
				if r.Description != "" {
					line += " " + descStyle.Render("# "+r.Description)
				}
				if r.Location != "" {
					line += " " + descStyle.Render("("+r.Location+")")
				}
				cmd.Println(line)
			}

			return nil
		},
	}

	flags.Set(cmd, &opts.configPath, "config", "c", "config file path")
	flags.Set(cmd, &opts.interactive, "interactive", "i", "launch interactive TUI search")

	return cmd
}

// searchResult is one line of `search` output.
type searchResult struct {
	Type        string
	Name        string
	Aliases     []string
	Description string
	Location    string // file, or file:line for a function inside a file
}

// searchResults matches query (case-insensitive substring) against every
// alias, script, and function. Files that define functions are searched per
// function: by its name, aliases, description, and the file's name, so a
// file name returns all of the functions in it.
func searchResults(items []domain.Alias, define func(domain.Alias) []domain.Definition, query string) []searchResult {
	query = strings.ToLower(query)
	matches := func(fields ...string) bool {
		for _, f := range fields {
			if strings.Contains(strings.ToLower(f), query) {
				return true
			}
		}
		return false
	}

	var results []searchResult
	for _, item := range items {
		fnType := string(item.Type)
		if fnType == "" {
			fnType = "alias"
		}
		var defs []domain.Definition
		if define != nil {
			defs = define(item)
		}
		if len(defs) == 0 {
			if matches(item.Name, item.Description, item.Value, fnType) {
				results = append(results, searchResult{
					Type: fnType, Name: item.Name, Description: item.Description, Location: item.SourceFile,
				})
			}
			continue
		}
		fileName := filepath.Base(item.SourceFile)
		for _, def := range defs {
			if !matches(append([]string{def.Name, def.Description, fileName, fnType}, def.Aliases...)...) {
				continue
			}
			results = append(results, searchResult{
				Type:        fnType,
				Name:        def.Name,
				Aliases:     def.Aliases,
				Description: def.Description,
				Location:    fmt.Sprintf("%s:%d", item.SourceFile, def.Line),
			})
		}
	}
	return results
}
