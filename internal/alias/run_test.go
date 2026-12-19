package alias

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/funcs/internal/domain"
)

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func defNamed(t *testing.T, path, name string) *domain.Definition {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ParseDefinitions(string(data)) {
		if d.Name == name {
			return &d
		}
	}
	t.Fatalf("no definition %q in %s", name, path)
	return nil
}

func TestArgsInfo(t *testing.T) {
	dir := t.TempDir()
	global := filepath.Join(dir, "global", "tools.sh")
	writeFile(t, global, `#!/bin/sh
# Greets someone
# Usage: greet <name>
greet() {
  echo "hi $1"
}

# no args here
now() {
  date # uses $1 only in a comment
}

# Args: [dir]
cdish() {
  ls
}

all() {
  printf '%s\n' "${@}"
}
`, 0o644)
	script := filepath.Join(dir, "scripts", "deploy.sh")
	writeFile(t, script, "#!/bin/sh\n# Script: deploy\n# Usage: deploy <env>\n\nmain() {\n  echo \"$*\"\n}\nmain \"$@\"\n", 0o755)
	plain := filepath.Join(dir, "scripts", "plain.sh")
	writeFile(t, plain, "#!/bin/sh\necho hello\n", 0o755)

	g := domain.Alias{Name: "tools", Type: domain.TypeGlobal, SourceFile: global}
	tests := []struct {
		name   string
		target RunTarget
		needs  bool
		usage  string
	}{
		{"positional arg", RunTarget{Alias: g, Def: defNamed(t, global, "greet")}, true, "greet <name>"},
		{"arg only in comment", RunTarget{Alias: g, Def: defNamed(t, global, "now")}, false, ""},
		{"usage header without refs", RunTarget{Alias: g, Def: defNamed(t, global, "cdish")}, true, "[dir]"},
		{"braced $@", RunTarget{Alias: g, Def: defNamed(t, global, "all")}, true, ""},
		{"script header", RunTarget{Alias: domain.Alias{Type: domain.TypeScript, SourceFile: script}}, true, "deploy <env>"},
		{"script without args", RunTarget{Alias: domain.Alias{Type: domain.TypeScript, SourceFile: plain}}, false, ""},
		{"alias", RunTarget{Alias: domain.Alias{Type: domain.TypeAlias, Value: "echo $1", SourceFile: global}}, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			needs, usage := ArgsInfo(tt.target)
			if needs != tt.needs || usage != tt.usage {
				t.Fatalf("ArgsInfo = (%v, %q), want (%v, %q)", needs, usage, tt.needs, tt.usage)
			}
		})
	}
}

func TestRunCmd(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}
	dir := t.TempDir()
	// The index defines a helper the global calls, as an interactive shell would.
	writeFile(t, filepath.Join(dir, "index.sh"), "helper() { printf 'helper:'; }\n", 0o644)
	global := filepath.Join(dir, "global", "it's.sh")
	writeFile(t, global, "greet() {\n  helper\n  echo \"hi $1 ($#)\"\n}\n", 0o644)
	script := filepath.Join(dir, "scripts", "count.sh")
	writeFile(t, script, "echo \"count $#: $*\"\n", 0o644) // not executable
	exe := filepath.Join(dir, "scripts", "exe.sh")
	writeFile(t, exe, "#!/bin/sh\necho \"exe $1\"\n", 0o755)

	m := NewManagerWithDir(dir, filepath.Join(dir, "scripts", "aliases.sh"), "sh", "", "", nil)
	run := func(target RunTarget, args string) string {
		t.Helper()
		out, err := m.RunCmd(target, args).CombinedOutput()
		if err != nil {
			t.Fatalf("run %q: %v\n%s\n--- code ---\n%s", args, err, out, m.RunCode(target, args))
		}
		return strings.TrimSpace(string(out))
	}

	g := domain.Alias{Name: "it's", Type: domain.TypeGlobal, SourceFile: global}
	if got := run(RunTarget{Alias: g, Def: defNamed(t, global, "greet")}, `"big world"`); got != "helper:hi big world (1)" {
		t.Errorf("function: got %q", got)
	}
	if got := run(RunTarget{Alias: domain.Alias{Type: domain.TypeScript, SourceFile: script}}, "a b"); got != "count 2: a b" {
		t.Errorf("non-executable script: got %q", got)
	}
	if got := run(RunTarget{Alias: domain.Alias{Type: domain.TypeScript, SourceFile: exe}}, "x"); got != "exe x" {
		t.Errorf("executable script: got %q", got)
	}
	if got := run(RunTarget{Alias: domain.Alias{Name: "say", Type: domain.TypeAlias, Value: "echo said"}}, "it"); got != "said it" {
		t.Errorf("alias: got %q", got)
	}
}

func TestCommandLine(t *testing.T) {
	target := RunTarget{Alias: domain.Alias{Name: "file"}, Def: &domain.Definition{Name: "greet"}}
	if got := CommandLine(target, " bob "); got != "greet bob" {
		t.Fatalf("got %q", got)
	}
	if got := CommandLine(RunTarget{Alias: domain.Alias{Name: "deploy"}}, ""); got != "deploy" {
		t.Fatalf("got %q", got)
	}
}
