package main

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/funcs/internal/alias"
	"github.com/funcs/internal/domain"
	"github.com/funcs/internal/ui"
)

// newTestListModel builds the interactive list over a functions dir with a
// global file defining greet (reads $1) and now (no args).
func newTestListModel(t *testing.T) aliasListModel {
	t.Helper()
	dir := t.TempDir()
	global := filepath.Join(dir, "global", "tools.sh")
	if err := os.MkdirAll(filepath.Dir(global), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "# Usage: greet <name>\ngreet() {\n  echo \"hi $1\"\n}\n\nnow() {\n  date\n}\n"
	if err := os.WriteFile(global, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	mgr := alias.NewManagerWithDir(dir, filepath.Join(dir, "scripts", "aliases.sh"), "sh", "", "", nil)
	items, err := mgr.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg := domain.Config{Editor: "true"}
	theme := ui.ThemeFromConfig(cfg)
	m := aliasListModel{
		browser: ui.NewBrowser(items, theme, ui.BrowserOptions{Definitions: mgr.Definitions}),
		theme:   theme,
		manager: mgr,
		config:  cfg,
	}
	// Wide enough for the split view, so enter runs instead of previewing.
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 160, Height: 40})
	return updated.(aliasListModel)
}

func press(t *testing.T, m aliasListModel, keys ...tea.KeyMsg) (aliasListModel, tea.Cmd) {
	t.Helper()
	var cmd tea.Cmd
	for _, k := range keys {
		var model tea.Model
		model, cmd = m.Update(k)
		m = model.(aliasListModel)
	}
	return m, cmd
}

var (
	keyEnter = tea.KeyMsg{Type: tea.KeyEnter}
	keyDown  = tea.KeyMsg{Type: tea.KeyDown}
	keyEsc   = tea.KeyMsg{Type: tea.KeyEsc}
)

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func selectItem(t *testing.T, m aliasListModel, name string) aliasListModel {
	t.Helper()
	for range 10 {
		if item, ok := m.browser.SelectedItem(); ok && item.Title() == name {
			return m
		}
		m, _ = press(t, m, keyDown)
	}
	t.Fatalf("item %q not found", name)
	return m
}

func TestListEnterRunsWithoutArgs(t *testing.T) {
	m := selectItem(t, newTestListModel(t), "now")
	m, cmd := press(t, m, keyEnter)
	if m.run == nil || m.run.target.Name() != "now" || m.run.args != "" {
		t.Fatalf("expected run request for now, got %+v", m.run)
	}
	if cmd == nil || !m.quitting {
		t.Fatal("expected the list to quit so the function can run")
	}
}

func TestListEnterPromptsForArgs(t *testing.T) {
	m := selectItem(t, newTestListModel(t), "greet")
	m, _ = press(t, m, keyEnter)
	if !m.argsMode || m.run != nil {
		t.Fatalf("expected args prompt, got argsMode=%v run=%+v", m.argsMode, m.run)
	}
	m, _ = press(t, m, runes("bob"), keyEnter)
	if m.run == nil || m.run.args != "bob" || m.run.target.Name() != "greet" {
		t.Fatalf("expected run greet bob, got %+v", m.run)
	}
}

func TestListArgsPromptCancel(t *testing.T) {
	m := selectItem(t, newTestListModel(t), "greet")
	m, _ = press(t, m, keyEnter, keyEsc)
	if m.argsMode || m.run != nil || m.quitting {
		t.Fatalf("expected prompt cancelled and list kept open")
	}
}

func TestListRunWithArgsKeyAlwaysPrompts(t *testing.T) {
	m := selectItem(t, newTestListModel(t), "now")
	m, _ = press(t, m, runes("r"))
	if !m.argsMode {
		t.Fatal("expected r to open the args prompt")
	}
}

func TestListOpenInEditor(t *testing.T) {
	m := selectItem(t, newTestListModel(t), "now")
	m, cmd := press(t, m, runes("o"))
	if cmd == nil {
		t.Fatal("expected o to return an exec command")
	}
	if m.quitting || m.run != nil {
		t.Fatal("o should keep the list open")
	}
	// Returning from the editor reloads the list and reports the result.
	model, _ := m.Update(editorClosedMsg{name: "now"})
	if model.(aliasListModel).quitting {
		t.Fatal("list should stay open after the editor closes")
	}
}
