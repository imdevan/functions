package alias

import (
	"os"
	"path/filepath"
	"strings"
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

var testTemplates = map[domain.FunctionType]string{
	domain.TypeGlobal: "{{.Shebang}}\n# Function: {{.Name}}\n# Description: {{.Description}}\n{{.Name}}() { :; }\n",
	domain.TypeLib:    "{{.Shebang}}\n# Function: {{.Name}}\n[ -n \"${_FLOAD_LIB_{{.UpperName}}:-}\" ] && return 0\n",
	domain.TypeScript: "{{.Shebang}}\n# Script: {{.Name}}\n# Alias: {{.AliasName}}\n",
}

func TestManager_Functions(t *testing.T) {
	tmpDir := t.TempDir()
	fnDir := filepath.Join(tmpDir, ".functions")
	aliasFile := filepath.Join(fnDir, "scripts", "aliases.zsh")

	m := NewManagerWithDir(fnDir, aliasFile, "zsh", "true", "al", nil).WithTemplates(testTemplates)

	for _, fn := range []domain.Alias{
		{Name: "my_global", Type: domain.TypeGlobal, Description: "Global test function"},
		{Name: "my_lib", Type: domain.TypeLib, Description: "Lib test function"},
		{Name: "my_script", Type: domain.TypeScript, Description: "Script test function"},
		{Name: "aliased", Type: domain.TypeScript, AliasName: "al2"},
	} {
		if err := m.Add(fn); err != nil {
			t.Fatalf("Add %s error = %v", fn.Name, err)
		}
	}

	// Files are created in their type folder with the shell extension.
	globalPath := filepath.Join(fnDir, "global", "my_global.zsh")
	libPath := filepath.Join(fnDir, "lib", "my_lib.zsh")
	scriptPath := filepath.Join(fnDir, "scripts", "my_script.zsh")
	for _, p := range []string{globalPath, libPath, scriptPath} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("expected %s to exist: %v", p, err)
		}
	}

	globalData, _ := os.ReadFile(globalPath)
	if !strings.HasPrefix(string(globalData), "#!/usr/bin/env zsh\n# Function: my_global\n# Description: Global test function") {
		t.Errorf("global template not rendered, got: %s", globalData)
	}
	libData, _ := os.ReadFile(libPath)
	if !strings.Contains(string(libData), "_FLOAD_LIB_MY_LIB") {
		t.Errorf("lib missing load guard, got: %s", libData)
	}

	// Scripts are executable.
	info, _ := os.Stat(scriptPath)
	if info.Mode().Perm()&0o100 == 0 {
		t.Errorf("script is not executable: %v", info.Mode())
	}

	// Global is sourced in index; adding again does not duplicate it.
	if err := m.Add(domain.Alias{Name: "my_global", Type: domain.TypeGlobal}); err != nil {
		t.Fatal(err)
	}
	indexData, err := os.ReadFile(filepath.Join(fnDir, "index.zsh"))
	if err != nil {
		t.Fatalf("index not created: %v", err)
	}
	if n := strings.Count(string(indexData), "global/my_global.zsh"); n != 1 {
		t.Errorf("expected 1 source line for my_global, got %d in:\n%s", n, indexData)
	}
	if strings.Contains(string(indexData), "my_lib") || strings.Contains(string(indexData), "my_script") {
		t.Errorf("only globals should be sourced in index, got:\n%s", indexData)
	}

	// Scripts get an alias (defaulting to the script name) in scripts/aliases.
	aliasData, err := os.ReadFile(aliasFile)
	if err != nil {
		t.Fatalf("alias file not created: %v", err)
	}
	for _, want := range []string{
		`alias my_script="` + scriptPath + `"`,
		`alias al2="` + filepath.Join(fnDir, "scripts", "aliased.zsh") + `"`,
	} {
		if !strings.Contains(string(aliasData), want) {
			t.Errorf("alias file missing %q, got:\n%s", want, aliasData)
		}
	}
	if strings.Contains(string(aliasData), "my_global") || strings.Contains(string(aliasData), "my_lib") {
		t.Errorf("only scripts should be aliased, got:\n%s", aliasData)
	}

	// Loaded items carry their types.
	items, err := m.Load()
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]domain.FunctionType{}
	for _, it := range items {
		types[it.Name] = it.Type
	}
	if types["my_global"] != domain.TypeGlobal || types["my_lib"] != domain.TypeLib || types["my_script"] != domain.TypeScript {
		t.Errorf("unexpected types: %v", types)
	}
}

func TestManager_IndexUsesExistingFile(t *testing.T) {
	fnDir := filepath.Join(t.TempDir(), ".functions")
	if err := os.MkdirAll(fnDir, 0o755); err != nil {
		t.Fatal(err)
	}
	existing := filepath.Join(fnDir, "index.sh")
	_ = os.WriteFile(existing, []byte("func_path=x\nsource $func_path/global/already.zsh"), 0o644)

	m := NewManagerWithDir(fnDir, "", "zsh", "", "", nil).WithTemplates(testTemplates)
	for _, name := range []string{"already", "fresh"} {
		if err := m.Add(domain.Alias{Name: name, Type: domain.TypeGlobal}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(fnDir, "index.zsh")); !os.IsNotExist(err) {
		t.Errorf("should reuse existing index.sh instead of creating index.zsh")
	}
	data, _ := os.ReadFile(existing)
	if strings.Count(string(data), "already.zsh") != 1 {
		t.Errorf("existing source line duplicated:\n%s", data)
	}
	if !strings.Contains(string(data), "\nsource \"") || !strings.Contains(string(data), "global/fresh.zsh\"") {
		t.Errorf("missing source line for fresh:\n%s", data)
	}
}

func TestManager_AddWithoutTemplate(t *testing.T) {
	m := NewManagerWithDir(t.TempDir(), "", "sh", "", "", nil)
	if err := m.Add(domain.Alias{Name: "x", Type: domain.TypeLib}); err == nil {
		t.Error("expected error when no template is configured")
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

func TestManager_RemoveUpdatesBarrels(t *testing.T) {
	tmp := t.TempDir()
	realDir := filepath.Join(tmp, "dotfiles", ".functions")
	fnDir := filepath.Join(tmp, ".functions") // symlinked, like a stowed ~/.functions
	if err := os.MkdirAll(realDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realDir, fnDir); err != nil {
		t.Fatal(err)
	}
	aliasFile := filepath.Join(fnDir, "scripts", "aliases.zsh")
	m := NewManagerWithDir(fnDir, aliasFile, "zsh", "", "", nil).WithTemplates(testTemplates)

	for _, fn := range []domain.Alias{
		{Name: "g1", Type: domain.TypeGlobal},
		{Name: "g2", Type: domain.TypeGlobal},
		{Name: "s1", Type: domain.TypeScript},
		{Name: "l1", Type: domain.TypeLib},
	} {
		if err := m.Add(fn); err != nil {
			t.Fatal(err)
		}
	}
	// Hand-written barrel entries: $func_path style source, a root-level function,
	// a similarly named file in another folder, and a script alias without a header.
	indexFile := filepath.Join(fnDir, "index.zsh")
	idx, _ := os.ReadFile(indexFile)
	extra := "func_path=\"$HOME/.functions\"\nsource $func_path/global/g1.zsh # dup\nsource $func_path/root.zsh\nsource $func_path/shared/root.zsh\n"
	_ = os.WriteFile(indexFile, append(idx, []byte(extra)...), 0o644)
	_ = os.WriteFile(filepath.Join(fnDir, "root.zsh"), []byte("root() { :; }\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(fnDir, "shared"), 0o755)
	scriptPath := filepath.Join(fnDir, "scripts", "s1.zsh")
	_ = os.WriteFile(scriptPath, []byte("echo s1\n"), 0o755) // no "# Alias:" header
	f, _ := os.OpenFile(aliasFile, os.O_APPEND|os.O_WRONLY, 0o644)
	_, _ = f.WriteString(`alias other="zsh ` + filepath.Join(realDir, "scripts", "s1.zsh") + "\"\nalias keep=\"echo keep\"\n")
	f.Close()

	// $func_path is not set in the env; it resolves to the functions dir.
	t.Setenv("func_path", "")

	res, err := m.Remove("g1")
	if err != nil {
		t.Fatal(err)
	}
	if res.IndexLines != 2 {
		t.Errorf("expected 2 index lines removed for g1, got %d", res.IndexLines)
	}
	if _, err := os.Stat(filepath.Join(fnDir, "global", "g1.zsh")); !os.IsNotExist(err) {
		t.Error("g1 file not removed")
	}

	res, err = m.Remove("root")
	if err != nil {
		t.Fatal(err)
	}
	if res.IndexLines != 1 {
		t.Errorf("expected 1 index line removed for root, got %d", res.IndexLines)
	}

	idx, _ = os.ReadFile(indexFile)
	if strings.Contains(string(idx), "g1.zsh") || strings.Contains(string(idx), "$func_path/root.zsh") {
		t.Errorf("index still references removed files:\n%s", idx)
	}
	for _, keep := range []string{"global/g2.zsh", "shared/root.zsh", "func_path="} {
		if !strings.Contains(string(idx), keep) {
			t.Errorf("index lost unrelated line %q:\n%s", keep, idx)
		}
	}

	res, err = m.Remove("s1")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(res.RemovedAliases, ",") != "s1,other" {
		t.Errorf("expected aliases s1,other removed, got %v", res.RemovedAliases)
	}
	aliases, _ := os.ReadFile(aliasFile)
	if strings.Contains(string(aliases), "s1") || !strings.Contains(string(aliases), "alias keep=") {
		t.Errorf("unexpected alias file:\n%s", aliases)
	}

	res, err = m.Remove("l1")
	if err != nil {
		t.Fatal(err)
	}
	if res.IndexLines != 0 || len(res.RemovedAliases) != 0 || res.RemovedFile == "" {
		t.Errorf("lib removal should only delete the file, got %+v", res)
	}
}

func TestManager_UpdateFunctionRenameScript(t *testing.T) {
	fnDir := filepath.Join(t.TempDir(), ".functions")
	aliasFile := filepath.Join(fnDir, "scripts", "aliases.zsh")
	m := NewManagerWithDir(fnDir, aliasFile, "zsh", "", "", nil).WithTemplates(testTemplates)
	if err := m.Add(domain.Alias{Name: "old", Type: domain.TypeScript}); err != nil {
		t.Fatal(err)
	}
	oldPath := filepath.Join(fnDir, "scripts", "old.zsh")
	body := "#!/usr/bin/env zsh\n# Script: old\n# Alias: old\n\necho \"my precious code\"\n"
	_ = os.WriteFile(oldPath, []byte(body), 0o755)
	f, _ := os.OpenFile(aliasFile, os.O_APPEND|os.O_WRONLY, 0o644)
	_, _ = f.WriteString("alias o2=\"zsh " + oldPath + "\"\nalias keep=\"echo keep\"\n")
	f.Close()

	updated, err := m.UpdateFunction("old", "new", "now described")
	if err != nil {
		t.Fatal(err)
	}
	newPath := filepath.Join(fnDir, "scripts", "new.zsh")
	if updated.SourceFile != newPath {
		t.Errorf("SourceFile = %q, want %q", updated.SourceFile, newPath)
	}
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Error("old file still exists")
	}
	data, _ := os.ReadFile(newPath)
	want := "#!/usr/bin/env zsh\n# Script: new\n# Description: now described\n# Alias: new\n\necho \"my precious code\"\n"
	if string(data) != want {
		t.Errorf("content =\n%s\nwant\n%s", data, want)
	}
	if info, _ := os.Stat(newPath); info.Mode().Perm()&0o100 == 0 {
		t.Error("script lost executable bit")
	}
	aliases, _ := os.ReadFile(aliasFile)
	for _, wantLine := range []string{`alias new="` + newPath + `"`, `alias o2="zsh ` + newPath + `"`, `alias keep="echo keep"`} {
		if !strings.Contains(string(aliases), wantLine) {
			t.Errorf("alias file missing %q:\n%s", wantLine, aliases)
		}
	}
	if strings.Contains(string(aliases), "old") {
		t.Errorf("alias file still references old:\n%s", aliases)
	}
}

func TestManager_UpdateFunctionRenameGlobal(t *testing.T) {
	fnDir := filepath.Join(t.TempDir(), ".functions")
	m := NewManagerWithDir(fnDir, filepath.Join(fnDir, "scripts", "aliases.zsh"), "zsh", "", "", nil).WithTemplates(testTemplates)
	_ = os.MkdirAll(filepath.Join(fnDir, "global"), 0o755)
	oldPath := filepath.Join(fnDir, "global", "greet.zsh")
	_ = os.WriteFile(oldPath, []byte("# Function: greet\n# Description: hi\n\nfunction greet() {\n  echo greet body\n}\nalias gr=\"greet\"\n"), 0o644)
	indexFile := filepath.Join(fnDir, "index.zsh")
	_ = os.WriteFile(indexFile, []byte("func_path=\"$HOME/.functions\"\nsource $func_path/global/greet.zsh # greet\nsource $func_path/global/greeter.zsh\n"), 0o644)
	t.Setenv("func_path", "")

	if _, err := m.UpdateFunction("greet", "hello", "hi"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(fnDir, "global", "hello.zsh"))
	if err != nil {
		t.Fatal(err)
	}
	want := "# Function: hello\n# Description: hi\n\nfunction hello() {\n  echo greet body\n}\nalias gr=\"hello\"\n"
	if string(data) != want {
		t.Errorf("content =\n%s\nwant\n%s", data, want)
	}
	idx, _ := os.ReadFile(indexFile)
	wantIdx := "func_path=\"$HOME/.functions\"\nsource $func_path/global/hello.zsh # greet\nsource $func_path/global/greeter.zsh\n"
	if string(idx) != wantIdx {
		t.Errorf("index =\n%s\nwant\n%s", idx, wantIdx)
	}
}

func TestManager_UpdateFunctionHeaderNameDiffersFromFile(t *testing.T) {
	fnDir := filepath.Join(t.TempDir(), ".functions")
	_ = os.MkdirAll(fnDir, 0o755)
	path := filepath.Join(fnDir, "utils.zsh")
	_ = os.WriteFile(path, []byte("# Function: vim_function\nvim_function() { :; }\nother() { :; }\n"), 0o644)
	m := NewManagerWithDir(fnDir, "", "zsh", "", "", nil)

	updated, err := m.UpdateFunction("vim_function", "vf", "")
	if err != nil {
		t.Fatal(err)
	}
	if updated.SourceFile != path {
		t.Errorf("file should not be renamed, got %q", updated.SourceFile)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "# Function: vf\nvf() { :; }\nother() { :; }\n" {
		t.Errorf("unexpected content:\n%s", data)
	}
}

func TestManager_UpdateFunctionConflict(t *testing.T) {
	fnDir := filepath.Join(t.TempDir(), ".functions")
	m := NewManagerWithDir(fnDir, filepath.Join(fnDir, "scripts", "aliases.zsh"), "zsh", "", "", nil).WithTemplates(testTemplates)
	for _, n := range []string{"a", "b"} {
		if err := m.Add(domain.Alias{Name: n, Type: domain.TypeLib}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := m.UpdateFunction("a", "b", ""); err == nil {
		t.Error("expected conflict error")
	}
	if _, err := os.Stat(filepath.Join(fnDir, "lib", "a.zsh")); err != nil {
		t.Error("original file should be untouched on conflict")
	}
}

func TestManager_Sync(t *testing.T) {
	fnDir := filepath.Join(t.TempDir(), ".functions")
	aliasFile := filepath.Join(fnDir, "scripts", "aliases.zsh")
	m := NewManagerWithDir(fnDir, aliasFile, "zsh", "", "", nil)
	t.Setenv("func_path", "")

	write := func(rel, content string) {
		p := filepath.Join(fnDir, rel)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write("global/in_index.zsh", "")
	write("global/not_in_index.zsh", "")
	write("lib/l.zsh", "")
	write("scripts/aliased.zsh", "")
	write("scripts/header.zsh", "# Alias: hd\n")
	write("scripts/plain.zsh", "")
	write("scripts/taken.zsh", "")
	write("root.zsh", "")
	write("index.zsh", strings.Join([]string{
		`func_path="$HOME/.functions"`,
		`source $func_path/global/in_index.zsh`,
		`source $func_path/global/gone.zsh # removed`,
		`source $func_path/root.zsh`,
		`source $func_path/shared/*.zsh`,
		`source /etc/outside-functions-dir.sh`,
		`# source $func_path/commented.zsh`,
		``,
	}, "\n"))
	write("scripts/aliases.zsh", strings.Join([]string{
		`alias aliased="` + filepath.Join(fnDir, "scripts", "aliased.zsh") + `"`,
		`alias taken="echo something else"`,
		`alias dead="` + filepath.Join(fnDir, "scripts", "dead.zsh") + `"`,
		`alias deadrun="zsh $HOME/does-not-matter/x.zsh"`,
		`alias cdhome="cd $HOME"`,
		`alias rel="git log --format=a/b"`,
		``,
	}, "\n"))

	plan, err := m.PlanSync()
	if err != nil {
		t.Fatal(err)
	}

	join := func(items []string) string { return strings.Join(items, ",") }
	var missingSources []string
	for _, p := range plan.MissingSources {
		missingSources = append(missingSources, strings.TrimPrefix(p, fnDir+"/"))
	}
	// alias file is not sourced in index yet either.
	if join(missingSources) != "global/not_in_index.zsh,scripts/aliases.zsh" {
		t.Errorf("MissingSources = %v", missingSources)
	}
	if len(plan.StaleSources) != 1 || !strings.Contains(plan.StaleSources[0].Text, "gone.zsh") {
		t.Errorf("StaleSources = %+v", plan.StaleSources)
	}
	var newAliases []string
	for _, a := range plan.MissingAliases {
		newAliases = append(newAliases, a.Name)
	}
	if join(newAliases) != "hd,plain" {
		t.Errorf("MissingAliases = %v", newAliases)
	}
	if len(plan.Conflicts) != 1 || !strings.HasSuffix(plan.Conflicts[0], "taken.zsh") {
		t.Errorf("Conflicts = %v", plan.Conflicts)
	}
	if len(plan.StaleAliases) != 1 || plan.StaleAliases[0].Name != "dead" {
		t.Errorf("StaleAliases = %+v", plan.StaleAliases)
	}

	// Remove the stale index line but keep the stale alias.
	if err := m.ApplySync(plan, plan.StaleSources, nil); err != nil {
		t.Fatal(err)
	}
	idx, _ := os.ReadFile(filepath.Join(fnDir, "index.zsh"))
	if strings.Contains(string(idx), "gone.zsh") {
		t.Errorf("stale source not removed:\n%s", idx)
	}
	for _, want := range []string{"global/not_in_index.zsh", "scripts/aliases.zsh", "source $func_path/root.zsh", "shared/*.zsh", "# source $func_path/commented.zsh"} {
		if !strings.Contains(string(idx), want) {
			t.Errorf("index missing %q:\n%s", want, idx)
		}
	}
	al, _ := os.ReadFile(aliasFile)
	for _, want := range []string{`alias hd="`, `alias plain="`, `alias dead="`, `alias taken="echo something else"`, `alias rel="git log --format=a/b"`} {
		if !strings.Contains(string(al), want) {
			t.Errorf("alias file missing %q:\n%s", want, al)
		}
	}

	// Second run: only the kept stale alias remains.
	plan, err = m.PlanSync()
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.MissingSources)+len(plan.StaleSources)+len(plan.MissingAliases) != 0 || len(plan.StaleAliases) != 1 {
		t.Errorf("unexpected second plan: %+v", plan)
	}
	if err := m.ApplySync(plan, nil, []string{"dead"}); err != nil {
		t.Fatal(err)
	}
	plan, _ = m.PlanSync()
	if !plan.IsEmpty() {
		t.Errorf("expected in sync, got %+v", plan)
	}
}
