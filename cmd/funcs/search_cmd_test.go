package main

import (
	"testing"

	"github.com/funcs/internal/domain"
)

func TestSearchResultsListsFunctionsInMatchingFile(t *testing.T) {
	items := []domain.Alias{
		{Name: "github", Value: "/f/github.sh", SourceFile: "/f/github.sh", Type: domain.TypeGlobal},
		{Name: "deploy", Value: "/f/scripts/deploy.sh", SourceFile: "/f/scripts/deploy.sh", Type: domain.TypeScript},
		{Name: "gs", Value: "git status", SourceFile: "/f/scripts/aliases.zsh", Type: domain.TypeAlias},
	}
	define := func(a domain.Alias) []domain.Definition {
		if a.Name != "github" {
			return nil
		}
		return []domain.Definition{
			{Name: "push", Line: 1, Aliases: []string{"gp"}},
			{Name: "pull", Line: 5, Description: "fetch and merge"},
		}
	}

	cases := []struct {
		query string
		want  []string
	}{
		{"github", []string{"push", "pull"}},
		{"gp", []string{"push"}},
		{"merge", []string{"pull"}},
		{"deploy", []string{"deploy"}},
		{"git status", []string{"gs"}},
	}
	for _, c := range cases {
		got := searchResults(items, define, c.query)
		var names []string
		for _, r := range got {
			names = append(names, r.Name)
		}
		if len(names) != len(c.want) {
			t.Fatalf("%q: got %v, want %v", c.query, names, c.want)
		}
		for i := range names {
			if names[i] != c.want[i] {
				t.Fatalf("%q: got %v, want %v", c.query, names, c.want)
			}
		}
	}

	if r := searchResults(items, define, "push")[0]; r.Location != "/f/github.sh:1" {
		t.Fatalf("location = %q", r.Location)
	}
}
