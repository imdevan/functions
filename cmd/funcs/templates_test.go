package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/funcs/internal/domain"
	"github.com/funcs/internal/testutil"
)

func TestLoadFunctionTemplates_UserOverridesBuiltin(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "script.tmpl"), []byte("custom {{.Name}}"), 0o644); err != nil {
		t.Fatal(err)
	}

	templates, err := loadFunctionTemplates(dir)
	if err != nil {
		t.Fatal(err)
	}
	builtin := builtinTemplates()
	if templates[domain.TypeScript] != "custom {{.Name}}" {
		t.Errorf("user script template not used: %q", templates[domain.TypeScript])
	}
	if templates[domain.TypeGlobal] != builtin[domain.TypeGlobal] || templates[domain.TypeLib] != builtin[domain.TypeLib] {
		t.Error("missing user templates should fall back to built-ins")
	}
}

func TestLoadFunctionTemplates_MissingDir(t *testing.T) {
	templates, err := loadFunctionTemplates(filepath.Join(t.TempDir(), "nope"))
	if err != nil {
		t.Fatal(err)
	}
	if len(templates) != len(domain.FileTypes) {
		t.Errorf("expected built-ins, got %v", templates)
	}
}

func TestLoadFunctionTemplates_InvalidTemplate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lib.tmpl")
	_ = os.WriteFile(path, []byte("{{.Name"), 0o644)

	_, err := loadFunctionTemplates(dir)
	if err == nil || !strings.Contains(err.Error(), path) {
		t.Errorf("expected error naming %s, got %v", path, err)
	}
}

func TestAddCmd_UsesEjectedTemplate(t *testing.T) {
	env := testutil.SetupTestEnv(t) // sets a temp XDG_CONFIG_HOME
	dir := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "funcs", "templates")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "script.tmpl"), []byte("{{.Shebang}}\n# my template for {{.Name}}\n"), 0o644)

	if err := runAddCmd(t, env.ConfigPath, "mine"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(env.TempDir, ".functions", "scripts", "mine.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "#!/usr/bin/env bash\n# my template for mine\n" {
		t.Errorf("ejected template not used, got:\n%s", data)
	}

	// Other types still use the built-in template.
	if err := runAddCmd(t, env.ConfigPath, "util", "-l"); err != nil {
		t.Fatal(err)
	}
	lib, _ := os.ReadFile(filepath.Join(env.TempDir, ".functions", "lib", "util.sh"))
	if !strings.Contains(string(lib), "_FLOAD_LIB_UTIL") {
		t.Errorf("lib should use built-in template, got:\n%s", lib)
	}
}
