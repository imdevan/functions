package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"

	"github.com/funcs/internal/testutil"
)

// setupEditorEnv points the test config's editor at a script that records the
// files it was asked to open.
func setupEditorEnv(t *testing.T) (env *testutil.TestEnv, opened func() []string) {
	t.Helper()
	env = testutil.SetupTestEnv(t)
	logPath := filepath.Join(env.TempDir, "opened.log")
	editorPath := filepath.Join(env.TempDir, "fake-editor")
	script := "#!/bin/sh\necho \"$1\" >> " + logPath + "\n"
	if err := os.WriteFile(editorPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	cfg := testutil.LoadTestConfig(t, env.ConfigPath)
	cfg.Editor = editorPath
	cfg.OpenInEditor = true
	data, err := toml.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(env.ConfigPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	return env, func() []string {
		data, err := os.ReadFile(logPath)
		if err != nil {
			return nil
		}
		return strings.Fields(string(data))
	}
}

func runRoot(t *testing.T, configPath string, args ...string) (string, error) {
	t.Helper()
	return testutil.RunCLI(t, newRootCmd(), append(args, "-c", configPath)...)
}

func TestRootName_OpensExistingScript(t *testing.T) {
	env, opened := setupEditorEnv(t)
	if err := runAddCmd(t, env.ConfigPath, "deploy"); err != nil {
		t.Fatal(err)
	}

	if _, err := runRoot(t, env.ConfigPath, "deploy"); err != nil {
		t.Fatal(err)
	}

	want := filepath.Join(env.TempDir, ".functions", "scripts", "deploy.sh")
	got := opened()
	if len(got) != 1 || got[0] != want {
		t.Fatalf("expected editor to open %s, got %v", want, got)
	}
}

func TestRootName_OpensGlobalByAliasName(t *testing.T) {
	env, opened := setupEditorEnv(t)
	if err := runAddCmd(t, env.ConfigPath, "greet", "-g", "-a", "hi"); err != nil {
		t.Fatal(err)
	}

	if _, err := runRoot(t, env.ConfigPath, "greet"); err != nil {
		t.Fatal(err)
	}

	want := filepath.Join(env.TempDir, ".functions", "global", "greet.sh")
	if got := opened(); len(got) != 1 || got[0] != want {
		t.Fatalf("expected editor to open %s, got %v", want, got)
	}
}

func TestRootName_MissingCreatesWithYes(t *testing.T) {
	env, opened := setupEditorEnv(t)

	out, err := runRoot(t, env.ConfigPath, "newfn", "-y")
	if err != nil {
		t.Fatal(err)
	}

	script := filepath.Join(env.TempDir, ".functions", "scripts", "newfn.sh")
	if _, err := os.Stat(script); err != nil {
		t.Fatalf("script not created: %v", err)
	}
	if strings.Contains(out, "Bookmark") {
		t.Errorf("should not create a bookmark:\n%s", out)
	}
	if got := opened(); len(got) != 1 || got[0] != script {
		t.Fatalf("expected new script opened in editor, got %v", got)
	}

	cfg := testutil.LoadTestConfig(t, env.ConfigPath)
	aliases, _ := os.ReadFile(cfg.ResolvedAliasFile())
	if strings.Contains(string(aliases), "cd ") {
		t.Errorf("unexpected bookmark alias written:\n%s", aliases)
	}
}
