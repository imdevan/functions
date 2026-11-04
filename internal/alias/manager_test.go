package alias

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/funcs/internal/domain"
)

func TestGenerateAlias(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		separator  string
		lowercase  bool
		partLength int
		want       string
	}{
		{
			name:       "simple path - first letter",
			path:       "/home/user/my-cool-project",
			separator:  "",
			lowercase:  true,
			partLength: 1,
			want:       "mcp",
		},
		{
			name:       "simple path - two letters",
			path:       "/home/user/my-cool-project",
			separator:  "",
			lowercase:  true,
			partLength: 2,
			want:       "mycopr",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GenerateAlias(tt.path, tt.separator, tt.lowercase, tt.partLength)
			if got != tt.want {
				t.Errorf("GenerateAlias() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestManager_AddAndGet(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "aliases.sh")

	m := NewManager(filePath, "bash", "true", "al", nil)

	al := domain.Alias{
		Name:        "test",
		Value:       "echo hello",
		Description: "Test alias",
	}

	if err := m.Add(al); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	got, err := m.Get("test")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if got.Name != al.Name || got.Value != al.Value || got.Description != al.Description {
		t.Errorf("Get() = %v, want %v", got, al)
	}
}

func TestManager_IndexFolders(t *testing.T) {
	tmpDir := t.TempDir()
	defaultFile := filepath.Join(tmpDir, "aliases.sh")

	// Create another file in a folder to scan
	scanDir := filepath.Join(tmpDir, "dotfiles")
	if err := os.MkdirAll(scanDir, 0o755); err != nil {
		t.Fatalf("failed to create scan dir: %v", err)
	}

	customFile := filepath.Join(scanDir, "custom.sh")
	content := "alias custom='echo scan' # custom description\n"
	if err := os.WriteFile(customFile, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write custom file: %v", err)
	}

	m := NewManager(defaultFile, "bash", "true", "al", []string{filepath.Join(scanDir, "*.sh")})

	aliases, err := m.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if len(aliases) != 1 {
		t.Fatalf("expected 1 alias, got %d", len(aliases))
	}

	if aliases[0].Name != "custom" || aliases[0].Value != "echo scan" || aliases[0].Description != "custom description" {
		t.Errorf("loaded alias is not correct: %+v", aliases[0])
	}

	// Try updating the custom alias and check if it writes back to the correct file
	aliases[0].Value = "echo updated"
	if err := m.Add(aliases[0]); err != nil {
		t.Fatalf("Add() update error = %v", err)
	}

	// Read custom file to verify it was updated
	data, err := os.ReadFile(customFile)
	if err != nil {
		t.Fatalf("failed to read custom file: %v", err)
	}

	expectedContent := "alias custom=\"echo updated\" # custom description\n"
	if string(data) != expectedContent {
		t.Errorf("custom file content = %q, want %q", string(data), expectedContent)
	}
}

func TestManager_FormatSingleAlias(t *testing.T) {
	tests := []struct {
		name       string
		shell      string
		alias      domain.Alias
		wantFormat string
	}{
		{
			name:       "bash simple no quotes",
			shell:      "bash",
			alias:      domain.Alias{Name: "t1", Value: "echo hi"},
			wantFormat: "alias t1=\"echo hi\"\n",
		},
		{
			name:       "bash with double quotes in value",
			shell:      "bash",
			alias:      domain.Alias{Name: "t1", Value: `echo "hi"`},
			wantFormat: "alias t1=\"echo 'hi'\"\n",
		},
		{
			name:       "bash with single quotes in value",
			shell:      "bash",
			alias:      domain.Alias{Name: "t1", Value: "echo 'hi'"},
			wantFormat: "alias t1=\"echo 'hi'\"\n",
		},
		{
			name:       "bash with description",
			shell:      "bash",
			alias:      domain.Alias{Name: "t1", Value: "echo hi", Description: "simple test"},
			wantFormat: "alias t1=\"echo hi\" # simple test\n",
		},
		{
			name:       "nushell with double quotes in value",
			shell:      "nushell",
			alias:      domain.Alias{Name: "t1", Value: `echo "hi"`, Description: "nu test"},
			wantFormat: "alias t1 = \"echo 'hi'\" # nu test\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			filePath := filepath.Join(tmpDir, "aliases.sh")
			m := NewManager(filePath, tt.shell, "false", "false", nil)
			got := m.formatSingleAlias(tt.alias)
			if got != tt.wantFormat {
				t.Errorf("formatSingleAlias() = %q, want %q", got, tt.wantFormat)
			}
		})
	}
}

func TestManager_Functions(t *testing.T) {
	tmpDir := t.TempDir()
	fnDir := filepath.Join(tmpDir, ".functions")
	aliasFile := filepath.Join(fnDir, "scripts", "aliases.sh")

	m := NewManagerWithDir(fnDir, aliasFile, "sh", "true", "al", nil)

	// 1. Add global function
	globalFn := domain.Alias{
		Name:        "my_global",
		Type:        domain.TypeGlobal,
		Description: "Global test function",
		AliasName:   "mg",
	}
	if err := m.Add(globalFn); err != nil {
		t.Fatalf("Add global error = %v", err)
	}

	// 2. Add lib function
	libFn := domain.Alias{
		Name:        "my_lib",
		Type:        domain.TypeLib,
		Description: "Lib test function",
	}
	if err := m.Add(libFn); err != nil {
		t.Fatalf("Add lib error = %v", err)
	}

	// 3. Add script function
	scriptFn := domain.Alias{
		Name:        "my_script",
		Type:        domain.TypeScript,
		Description: "Script test function",
		AliasName:   "ms",
	}
	if err := m.Add(scriptFn); err != nil {
		t.Fatalf("Add script error = %v", err)
	}

	// Verify loaded items
	items, err := m.Load()
	if err != nil {
		t.Fatalf("Load error = %v", err)
	}

	if len(items) < 3 {
		t.Fatalf("expected at least 3 items, got %d", len(items))
	}

	// Verify files created with double-load guards
	globalData, err := os.ReadFile(filepath.Join(fnDir, "global", "my_global.sh"))
	if err != nil {
		t.Fatalf("global file not created: %v", err)
	}
	if !containsString(string(globalData), "_FLOAD_GLOBAL_MY_GLOBAL") {
		t.Errorf("global function missing double load guard, got: %s", string(globalData))
	}

	libData, err := os.ReadFile(filepath.Join(fnDir, "lib", "my_lib.sh"))
	if err != nil {
		t.Fatalf("lib file not created: %v", err)
	}
	if !containsString(string(libData), "_FLOAD_LIB_MY_LIB") {
		t.Errorf("lib function missing double load guard, got: %s", string(libData))
	}

	scriptData, err := os.ReadFile(filepath.Join(fnDir, "scripts", "my_script.sh"))
	if err != nil {
		t.Fatalf("script file not created: %v", err)
	}
	if !containsString(string(scriptData), "_FLOAD_SCRIPTS_MY_SCRIPT") {
		t.Errorf("script function missing double load guard, got: %s", string(scriptData))
	}
}

func containsString(s, substr string) bool {
	return filepath.HasPrefix(s, substr) || len(s) >= len(substr) && (s == substr || findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestManager_LoadAllFunctionFiles(t *testing.T) {
	fnDir := filepath.Join(t.TempDir(), ".functions")
	aliasFile := filepath.Join(fnDir, "scripts", "aliases.sh")

	files := map[string]string{
		"index.sh":           "source ./gpt.sh\n",
		"gpt.sh":             "# Function: gpt\n# Description: ask gpt\n",
		"math.sh":            "math() { :; }\n",
		"shared/colors.sh":   "colors() { :; }\n",
		"global/g.sh":        "g() { :; }\n",
		"lib/l.sh":           "l() { :; }\n",
		"scripts/s.sh":       "echo s\n",
		"scripts/aliases.sh": "alias ss=\"s\"\n",
		"math.sh.zwc":        "compiled",
		".git/config":        "ignored",
		".hidden.sh":         "ignored",
	}
	for rel, content := range files {
		p := filepath.Join(fnDir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	m := NewManagerWithDir(fnDir, aliasFile, "sh", "true", "al", nil)
	items, err := m.Load()
	if err != nil {
		t.Fatalf("Load error = %v", err)
	}

	got := map[string]domain.FunctionType{}
	for _, it := range items {
		got[it.Name] = it.Type
	}

	want := map[string]domain.FunctionType{
		"gpt":    domain.TypeFunction,
		"math":   domain.TypeFunction,
		"colors": domain.TypeFunction,
		"g":      domain.TypeGlobal,
		"l":      domain.TypeLib,
		"s":      domain.TypeScript,
		"ss":     domain.TypeAlias,
	}
	if len(got) != len(want) {
		t.Errorf("got %d items %v, want %d", len(got), got, len(want))
	}
	for name, typ := range want {
		if got[name] != typ {
			t.Errorf("item %q type = %q, want %q", name, got[name], typ)
		}
	}
	for _, excluded := range []string{"index", "aliases", "config", ".hidden"} {
		if _, ok := got[excluded]; ok {
			t.Errorf("expected %q to be excluded", excluded)
		}
	}

	// Deleting a root-level function removes its file.
	if err := m.Delete("math"); err != nil {
		t.Fatalf("Delete error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(fnDir, "math.sh")); !os.IsNotExist(err) {
		t.Errorf("expected math.sh to be removed")
	}
}

func TestManager_LoadSymlinkedFunctionsDir(t *testing.T) {
	tmp := t.TempDir()
	realDir := filepath.Join(tmp, "dotfiles", ".functions")
	if err := os.MkdirAll(filepath.Join(realDir, "shared"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(realDir, "a.sh"), []byte("# Function: ${function_name}\n"), 0o644)
	_ = os.WriteFile(filepath.Join(realDir, "shared", "b.sh"), []byte("b() { :; }\n"), 0o644)
	// Symlink loop must not hang.
	_ = os.Symlink(realDir, filepath.Join(realDir, "shared", "loop"))

	link := filepath.Join(tmp, ".functions")
	if err := os.Symlink(realDir, link); err != nil {
		t.Fatal(err)
	}

	m := NewManagerWithDir(link, "", "sh", "true", "al", nil)
	items, err := m.Load()
	if err != nil {
		t.Fatalf("Load error = %v", err)
	}
	names := map[string]string{}
	for _, it := range items {
		names[it.Name] = it.SourceFile
	}
	if len(names) != 2 {
		t.Fatalf("expected 2 items, got %v", names)
	}
	if names["a"] != filepath.Join(link, "a.sh") {
		t.Errorf("a source = %q, want path under symlinked dir", names["a"])
	}
	if _, ok := names["b"]; !ok {
		t.Errorf("expected shared/b.sh to be listed")
	}
}
