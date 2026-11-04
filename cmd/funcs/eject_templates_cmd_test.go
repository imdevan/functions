package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/funcs/internal/domain"
)

func TestEjectTemplates_WritesAll(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cmd := newRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"eject-templates"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	dir := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "funcs", "templates")
	for t2, want := range functionTemplates() {
		got, err := os.ReadFile(filepath.Join(dir, templateFileName(t2)))
		if err != nil {
			t.Fatalf("%s template not ejected: %v", t2, err)
		}
		if string(got) != want {
			t.Errorf("%s template content differs from built-in", t2)
		}
	}
	if !strings.Contains(out.String(), "Templates Exported!") || strings.Contains(out.String(), "Bookmark") {
		t.Errorf("unexpected output:\n%s", out.String())
	}
	for _, ft := range domain.FileTypes {
		if !strings.Contains(out.String(), filepath.Join(dir, templateFileName(ft))) {
			t.Errorf("output missing location of %s template:\n%s", ft, out.String())
		}
	}
}

func TestEjectTemplates_SkipsExistingUnlessForced(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "templates")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	custom := filepath.Join(dir, "script.tmpl")
	_ = os.WriteFile(custom, []byte("custom"), 0o644)

	cmd := newEjectTemplatesCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)

	if err := runEjectTemplates(cmd, []string{"script", "s"}, &ejectTemplatesOptions{}, dir); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(custom); string(data) != "custom" {
		t.Errorf("existing template overwritten without --force")
	}
	if _, err := os.Stat(filepath.Join(dir, "global.tmpl")); !os.IsNotExist(err) {
		t.Errorf("only the requested template should be ejected")
	}
	if !strings.Contains(out.String(), "skipped") || !strings.Contains(out.String(), "No templates written.") {
		t.Errorf("unexpected output:\n%s", out.String())
	}

	if err := runEjectTemplates(cmd, []string{"script"}, &ejectTemplatesOptions{force: true}, dir); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(custom); string(data) != functionTemplates()[domain.TypeScript] {
		t.Errorf("--force did not overwrite template")
	}
}

func TestEjectTemplates_InvalidType(t *testing.T) {
	cmd := newEjectTemplatesCmd()
	if err := runEjectTemplates(cmd, []string{"bogus"}, &ejectTemplatesOptions{}, t.TempDir()); err == nil {
		t.Error("expected error for invalid template type")
	}
}
