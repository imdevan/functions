package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/funcs/internal/testutil"
	"github.com/funcs/internal/ui"
)

func runSyncCmd(t *testing.T, configPath string, args ...string) (string, error) {
	t.Helper()
	cmd := newRootCmd()
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append(append([]string{"sync"}, args...), "-c", configPath))
	err := cmd.Execute()
	return out.String(), err
}

// setupSyncEnv creates a script without an alias and a stale alias + index line.
func setupSyncEnv(t *testing.T) (*testutil.TestEnv, string, string) {
	t.Helper()
	env := testutil.SetupTestEnv(t)
	fnDir := filepath.Join(env.TempDir, ".functions")
	_ = os.MkdirAll(filepath.Join(fnDir, "scripts"), 0o755)
	_ = os.WriteFile(filepath.Join(fnDir, "scripts", "orphan.sh"), []byte("echo hi\n"), 0o755)
	_ = os.WriteFile(filepath.Join(fnDir, "index.sh"), []byte("source \""+filepath.Join(fnDir, "global", "gone.sh")+"\"\n"), 0o644)

	cfg := testutil.LoadTestConfig(t, env.ConfigPath)
	aliasFile := cfg.ResolvedAliasFile()
	_ = os.WriteFile(aliasFile, []byte("alias dead=\""+filepath.Join(fnDir, "scripts", "dead.sh")+"\"\n"), 0o644)
	return env, filepath.Join(fnDir, "index.sh"), aliasFile
}

func stubPrompt(t *testing.T, fn func(options []string) ([]int, error)) {
	t.Helper()
	orig := removalPrompt
	removalPrompt = func(_ ui.Theme, options []string) ([]int, error) { return fn(options) }
	t.Cleanup(func() { removalPrompt = orig })
}

func TestSyncCmd_DryRun(t *testing.T) {
	env, indexFile, aliasFile := setupSyncEnv(t)
	beforeIdx, _ := os.ReadFile(indexFile)
	beforeAl, _ := os.ReadFile(aliasFile)

	out, err := runSyncCmd(t, env.ConfigPath, "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"+ alias orphan", "- alias dead", "gone.sh"} {
		if !strings.Contains(out, want) {
			t.Errorf("dry run output missing %q:\n%s", want, out)
		}
	}
	afterIdx, _ := os.ReadFile(indexFile)
	afterAl, _ := os.ReadFile(aliasFile)
	if string(beforeIdx) != string(afterIdx) || string(beforeAl) != string(afterAl) {
		t.Error("dry run modified files")
	}
}

func TestSyncCmd_PromptSelection(t *testing.T) {
	env, indexFile, aliasFile := setupSyncEnv(t)
	var got []string
	stubPrompt(t, func(options []string) ([]int, error) {
		got = options
		return []int{0}, nil // remove the index line, keep the alias
	})

	out, err := runSyncCmd(t, env.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("expected one prompt with 2 options (index line + alias), got %v", got)
	}
	if !strings.Contains(out, "Synced!") {
		t.Errorf("unexpected output:\n%s", out)
	}
	idx, _ := os.ReadFile(indexFile)
	if strings.Contains(string(idx), "gone.sh") {
		t.Errorf("selected index line not removed:\n%s", idx)
	}
	al, _ := os.ReadFile(aliasFile)
	if !strings.Contains(string(al), "alias dead=") || !strings.Contains(string(al), "alias orphan=") {
		t.Errorf("unexpected alias file:\n%s", al)
	}
}

func TestSyncCmd_CancelledPromptChangesNothing(t *testing.T) {
	env, _, aliasFile := setupSyncEnv(t)
	stubPrompt(t, func([]string) ([]int, error) { return nil, ui.ErrFormCancelled })
	before, _ := os.ReadFile(aliasFile)

	if _, err := runSyncCmd(t, env.ConfigPath); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(aliasFile)
	if string(before) != string(after) {
		t.Error("cancelled sync modified the alias file")
	}
}

func TestSyncCmd_YesAndInSync(t *testing.T) {
	env, _, aliasFile := setupSyncEnv(t)
	stubPrompt(t, func([]string) ([]int, error) {
		t.Fatal("prompt should not run with --yes")
		return nil, nil
	})
	if _, err := runSyncCmd(t, env.ConfigPath, "-y"); err != nil {
		t.Fatal(err)
	}
	al, _ := os.ReadFile(aliasFile)
	if strings.Contains(string(al), "dead") {
		t.Errorf("stale alias not removed with -y:\n%s", al)
	}

	out, err := runSyncCmd(t, env.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Already in sync!") {
		t.Errorf("expected in-sync message, got:\n%s", out)
	}
}
