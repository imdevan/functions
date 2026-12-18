package ui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/funcs/internal/domain"
)

func testTheme() Theme { return ThemeFromConfig(domain.DefaultConfig()) }

// fixtureItems writes an alias file and a script and returns items for them.
func fixtureItems(t *testing.T) []domain.Alias {
	t.Helper()
	dir := t.TempDir()
	aliases := filepath.Join(dir, "aliases.zsh")
	script := filepath.Join(dir, "deploy.zsh")
	writeFile(t, aliases, "# aliases\nalias gs='git status'\nalias ll='ls -la'\n")
	writeFile(t, script, "# Description: ship it\ndeploy() {\n\techo deploying\n}\n")
	return []domain.Alias{
		{Name: "deploy", Value: script, Description: "ship it", SourceFile: script, Type: domain.TypeScript},
		{Name: "gs", Value: "git status", SourceFile: aliases, Type: domain.TypeAlias, Line: 2},
		{Name: "ll", Value: "ls -la", SourceFile: aliases, Type: domain.TypeAlias, Line: 3},
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func keyMsg(s string) tea.KeyMsg {
	switch s {
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func newTestBrowser(t *testing.T, width int) Browser {
	t.Helper()
	b := NewBrowser(fixtureItems(t), testTheme(), BrowserOptions{})
	b, _ = b.Update(tea.WindowSizeMsg{Width: width, Height: 30})
	return b
}

func TestBrowserSplitShowsCodeOnRight(t *testing.T) {
	b := newTestBrowser(t, 120)
	if !b.Split() {
		t.Fatal("expected split layout at 120 columns")
	}
	lines := strings.Split(ansi.Strip(b.View()), "\n")
	// The first content row holds the search on the left and the selected
	// item's name on the right.
	row := lines[1]
	search, name := strings.Index(row, "❯"), strings.Index(row, "deploy")
	if search < 0 || name < 0 || name < search {
		t.Fatalf("expected search left of preview title, got %q", row)
	}
	if !strings.Contains(ansi.Strip(b.View()), "echo deploying") {
		t.Fatal("preview should show the script source")
	}
}

func TestBrowserNarrowHidesPreview(t *testing.T) {
	b := newTestBrowser(t, 60)
	if b.Split() {
		t.Fatal("expected single pane at 60 columns")
	}
	if strings.Contains(ansi.Strip(b.View()), "echo deploying") {
		t.Fatal("preview should be hidden until opened")
	}
	b.OpenPreview()
	if !strings.Contains(ansi.Strip(b.View()), "echo deploying") {
		t.Fatal("preview mode should show the source")
	}
}

func TestBrowserCyclesTypes(t *testing.T) {
	b := newTestBrowser(t, 120)
	if got := b.types; len(got) != 3 {
		t.Fatalf("types = %v, want all, scripts, aliases", got)
	}
	b, _ = b.Update(keyMsg("tab"))
	if v, total := b.Count(); v != 1 || total != 1 {
		t.Fatalf("scripts: count = %d/%d", v, total)
	}
	b, _ = b.Update(keyMsg("tab"))
	if v, _ := b.Count(); v != 2 || b.Selected().Name != "gs" {
		t.Fatalf("aliases: count = %d, selected = %v", v, b.Selected())
	}
}

func TestBrowserSearchFocus(t *testing.T) {
	b := newTestBrowser(t, 120)
	if !b.ListFocused() {
		t.Fatal("list should have focus initially")
	}
	b, _ = b.Update(keyMsg("/"))
	if b.ListFocused() {
		t.Fatal("/ should focus the search")
	}
	for _, r := range "ll" {
		b, _ = b.Update(keyMsg(string(r)))
	}
	if sel := b.Selected(); sel == nil || sel.Name != "ll" {
		t.Fatalf("selected = %v, want ll", sel)
	}
	if b.preview.HighlightStart != 3 {
		t.Fatalf("highlight = %d, want alias line 3", b.preview.HighlightStart)
	}
	b, _ = b.Update(keyMsg("esc"))
	if !b.ListFocused() {
		t.Fatal("esc should return focus to the list")
	}
	if !b.ClearSearch() || b.ClearSearch() {
		t.Fatal("ClearSearch should clear once")
	}
}

func TestBrowserSetItemsKeepsSelection(t *testing.T) {
	b := newTestBrowser(t, 120)
	items := fixtureItems(t)
	b, _ = b.Update(keyMsg("j"))
	if b.Selected().Name != "gs" {
		t.Fatalf("selected = %s", b.Selected().Name)
	}
	b.SetItems(items[1:])
	if b.Selected().Name != "gs" {
		t.Fatalf("after reload selected = %s, want gs", b.Selected().Name)
	}
}

func TestMatchIndices(t *testing.T) {
	got := MatchIndices("alias gs='git status'", "gs", "")
	if len(got) != 2 || got[0] != 6 {
		t.Fatalf("got %v", got)
	}
	if got := MatchIndices("gsx", "gs", ""); len(got) != 0 {
		t.Fatalf("whole-word match expected, got %v", got)
	}
}

func TestBrowserSearchMatchesFileName(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "github.sh")
	writeFile(t, file, "push() {\n  git push\n}\n\npull() {\n  git pull\n}\nalias gp=\"push\"\n")
	items := []domain.Alias{
		{Name: "github", Value: file, SourceFile: file, Type: domain.TypeGlobal},
		{Name: "other", Value: "echo hi", Type: domain.TypeAlias},
	}
	define := func(a domain.Alias) []domain.Definition {
		if a.Name != "github" {
			return nil
		}
		return []domain.Definition{
			{Name: "push", Line: 1, EndLine: 3, Aliases: []string{"gp"}},
			{Name: "pull", Line: 5, EndLine: 7},
		}
	}
	b := NewBrowser(items, testTheme(), BrowserOptions{Definitions: define})
	b, _ = b.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	if _, total := b.Count(); total != 3 {
		t.Fatalf("expected each function as an item plus the alias, got %d", total)
	}

	b, _ = b.Update(keyMsg("/"))
	b, _ = b.Update(keyMsg("github"))
	var names []string
	for _, it := range b.list.VisibleItems() {
		names = append(names, it.(AliasItem).Title())
	}
	sort.Strings(names)
	if strings.Join(names, ",") != "pull,push" {
		t.Fatalf("search by file name = %v, want push,pull", names)
	}
	for b.Selected() != nil {
		if item, _ := b.SelectedItem(); item.Title() == "push" {
			break
		}
		b.list.CursorDown()
		b.syncPreview()
	}
	if b.preview.HighlightStart != 1 || b.preview.HighlightEnd != 3 {
		t.Fatalf("highlight = %d-%d, want 1-3", b.preview.HighlightStart, b.preview.HighlightEnd)
	}
	if sel := b.Selected(); sel == nil || sel.Name != "github" {
		t.Fatalf("actions should target the file entry, got %v", sel)
	}

	b.ClearSearch()
	b, _ = b.Update(keyMsg("gp"))
	if item, ok := b.SelectedItem(); !ok || item.Title() != "push" {
		t.Fatalf("search by alias should find push")
	}
}
