package alias

import (
	"reflect"
	"testing"

	"github.com/funcs/internal/domain"
)

func TestParseDefinitions(t *testing.T) {
	src := `#!/bin/sh
DEFAULT='x'

# Helper function to get the name of a repo
get_repo_name() {
  basename "$(git rev-parse --show-toplevel)"
}

function git_add_commit() {
  git add . && git commit -m "$1" # commit {all}
}
alias gac="git_add_commit"
alias gac2='git_add_commit --amend'

# Function: casu
# Description:
#   checkout branch and push upstream
# Usage: casu name
function casu () {
  inner() { echo nested; }
  git checkout -b "$1"
}
one_liner() { echo "${1:-hi}"; }
`
	got := ParseDefinitions(src)
	want := []domain.Definition{
		{Name: "get_repo_name", Line: 5, EndLine: 7, Description: "Helper function to get the name of a repo"},
		{Name: "git_add_commit", Line: 9, EndLine: 11, Aliases: []string{"gac", "gac2"}},
		{Name: "casu", Line: 19, EndLine: 22, Description: "checkout branch and push upstream"},
		{Name: "one_liner", Line: 23, EndLine: 23},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

func TestDefinitionsSkipsScripts(t *testing.T) {
	m := &Manager{}
	if defs := m.Definitions(domain.Alias{Type: domain.TypeScript, SourceFile: "/nonexistent"}); defs != nil {
		t.Fatalf("scripts should not expand, got %v", defs)
	}
}
