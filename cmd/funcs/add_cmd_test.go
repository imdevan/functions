package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/funcs/internal/testutil"
)

func runAddCmd(t *testing.T, configPath string, args ...string) error {
	t.Helper()
	cmd := newRootCmd()
	cmd.SetArgs(append(append([]string{"add"}, args...), "-c", configPath, "-n"))
	return cmd.Execute()
}

func TestAddCmd_DefaultsToScript(t *testing.T) {
	env := testutil.SetupTestEnv(t)
	if err := runAddCmd(t, env.ConfigPath, "deploy", "-d", "Deploy it"); err != nil {
		t.Fatal(err)
	}
	fnDir := filepath.Join(env.TempDir, ".functions")
	data, err := os.ReadFile(filepath.Join(fnDir, "scripts", "deploy.sh"))
	if err != nil {
		t.Fatalf("script not created: %v", err)
	}
	for _, want := range []string{"#!/usr/bin/env bash", "# Script: deploy", "# Description: Deploy it", "# Alias: deploy", `main "$@"`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("script missing %q:\n%s", want, data)
		}
	}
	cfg := testutil.LoadTestConfig(t, env.ConfigPath)
	aliases, _ := os.ReadFile(cfg.ResolvedAliasFile())
	if !strings.Contains(string(aliases), "alias deploy=") {
		t.Errorf("script alias not written:\n%s", aliases)
	}
}

func TestAddCmd_TypeFlags(t *testing.T) {
	env := testutil.SetupTestEnv(t)
	fnDir := filepath.Join(env.TempDir, ".functions")

	if err := runAddCmd(t, env.ConfigPath, "greet", "-g", "-a", "hi"); err != nil {
		t.Fatal(err)
	}
	if err := runAddCmd(t, env.ConfigPath, "strs", "-l"); err != nil {
		t.Fatal(err)
	}

	global, err := os.ReadFile(filepath.Join(fnDir, "global", "greet.sh"))
	if err != nil {
		t.Fatalf("global not created: %v", err)
	}
	if !strings.Contains(string(global), `alias hi="greet"`) {
		t.Errorf("global alias not rendered:\n%s", global)
	}
	index, err := os.ReadFile(filepath.Join(fnDir, "index.sh"))
	if err != nil || !strings.Contains(string(index), "global/greet.sh") {
		t.Errorf("global not sourced in index (err=%v):\n%s", err, index)
	}

	lib, err := os.ReadFile(filepath.Join(fnDir, "lib", "strs.sh"))
	if err != nil {
		t.Fatalf("lib not created: %v", err)
	}
	if !strings.Contains(string(lib), "_FLOAD_LIB_STRS") {
		t.Errorf("lib missing load guard:\n%s", lib)
	}
	if strings.Contains(string(index), "strs") {
		t.Errorf("lib should not be sourced in index:\n%s", index)
	}
}

func TestAddCmd_TypeFlagsMutuallyExclusive(t *testing.T) {
	env := testutil.SetupTestEnv(t)
	if err := runAddCmd(t, env.ConfigPath, "x", "-g", "-l"); err == nil {
		t.Error("expected error when combining -g and -l")
	}
}

func TestAddCmd_ExistingRequiresForce(t *testing.T) {
	env := testutil.SetupTestEnv(t)
	if err := runAddCmd(t, env.ConfigPath, "dup"); err != nil {
		t.Fatal(err)
	}
	if err := runAddCmd(t, env.ConfigPath, "dup"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("expected already exists error, got %v", err)
	}
	if err := runAddCmd(t, env.ConfigPath, "dup", "-f"); err != nil {
		t.Errorf("expected --force to overwrite, got %v", err)
	}
}

func TestAddCmd_DefaultFuncTypeConfig(t *testing.T) {
	env := testutil.SetupTestEnv(t)
	// The test config is marshalled from domain.Config, so the key is present but empty.
	data, _ := os.ReadFile(env.ConfigPath)
	content := strings.Replace(string(data), "default_func_type = ''", "default_func_type = 'lib'", 1)
	if content == string(data) {
		t.Fatalf("default_func_type not found in test config:\n%s", data)
	}
	if err := os.WriteFile(env.ConfigPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := runAddCmd(t, env.ConfigPath, "util"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(env.TempDir, ".functions", "lib", "util.sh")); err != nil {
		t.Errorf("expected lib created from default_func_type: %v", err)
	}
}

func TestRemoveCmd_RemovesScriptAndAlias(t *testing.T) {
	env := testutil.SetupTestEnv(t)
	if err := runAddCmd(t, env.ConfigPath, "gone"); err != nil {
		t.Fatal(err)
	}
	if err := runAddCmd(t, env.ConfigPath, "gg", "-g"); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"gone", "gg"} {
		cmd := newRootCmd()
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetArgs([]string{"rm", name, "-f", "-c", env.ConfigPath})
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "Removed!") {
			t.Errorf("unexpected output:\n%s", out.String())
		}
	}

	fnDir := filepath.Join(env.TempDir, ".functions")
	if _, err := os.Stat(filepath.Join(fnDir, "scripts", "gone.sh")); !os.IsNotExist(err) {
		t.Error("script file not removed")
	}
	cfg := testutil.LoadTestConfig(t, env.ConfigPath)
	aliases, _ := os.ReadFile(cfg.ResolvedAliasFile())
	if strings.Contains(string(aliases), "gone") {
		t.Errorf("alias not removed:\n%s", aliases)
	}
	index, _ := os.ReadFile(filepath.Join(fnDir, "index.sh"))
	if strings.Contains(string(index), "gg.sh") {
		t.Errorf("index source line not removed:\n%s", index)
	}
}
