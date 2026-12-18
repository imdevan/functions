package alias

import (
	"bufio"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

	"github.com/funcs/internal/adapters/shell"
	"github.com/funcs/internal/domain"
	"github.com/funcs/internal/utils"
)

var (
	ErrAliasNotFound = errors.New("alias not found")
	ErrInvalidAlias  = errors.New("invalid alias: must contain only alphanumeric characters, hyphens, and underscores")
	ErrReservedAlias = errors.New("invalid alias: cannot use shell reserved keywords")
)

var reservedKeywords = map[string]bool{
	"if":       true,
	"then":     true,
	"else":     true,
	"elif":     true,
	"fi":       true,
	"case":     true,
	"esac":     true,
	"for":      true,
	"select":   true,
	"while":    true,
	"until":    true,
	"do":       true,
	"done":     true,
	"in":       true,
	"function": true,
	"time":     true,
	"switch":   true,
	"begin":    true,
	"end":      true,
	"and":      true,
	"or":       true,
	"not":      true,
	"match":    true,
	"loop":     true,
	"def":      true,
	"alias":    true,
	"export":   true,
	"use":      true,
	"let":      true,
	"mut":      true,
	"const":    true,
}

func IsReservedKeyword(alias string) bool {
	return reservedKeywords[strings.ToLower(alias)]
}

func IsValidAlias(alias string) bool {
	if len(alias) == 0 {
		return false
	}
	for _, r := range alias {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// Manager handles alias and function CRUD operations.
type Manager struct {
	functionsDir     string
	filePath         string
	shell            string
	functionAlias    string
	interactiveAlias string
	indexFolders     []string
	shellAdapter     *shell.Adapter
	// scanAll enables listing every file under functionsDir. When false only
	// the global, lib, and scripts folders are scanned; this is used when the
	// functions dir is inferred from the alias file location and may not be a
	// dedicated functions directory.
	scanAll bool
	// templates used by Add to create function files, keyed by type.
	templates map[domain.FunctionType]string
}

// NewManager creates a new alias/function manager.
func NewManager(filePath string, shellType string, functionAlias string, interactiveAlias string, indexFolders []string) *Manager {
	expPath := expandPath(filePath)
	parent := filepath.Dir(expPath)
	grandParent := filepath.Dir(parent)

	functionsDir := grandParent
	scanAll := true
	baseParent := filepath.Base(parent)
	if baseParent != "scripts" && baseParent != "global" && baseParent != "lib" {
		functionsDir = parent
		scanAll = false
	}
	return &Manager{
		functionsDir:     functionsDir,
		filePath:         expPath,
		shell:            shellType,
		functionAlias:    functionAlias,
		interactiveAlias: interactiveAlias,
		indexFolders:     indexFolders,
		shellAdapter:     shell.New(shellType),
		scanAll:          scanAll,
	}
}

// NewManagerWithDir creates a manager with explicit functions directory and alias file.
func NewManagerWithDir(functionsDir string, filePath string, shellType string, functionAlias string, interactiveAlias string, indexFolders []string) *Manager {
	expDir := expandPath(functionsDir)
	if expDir == "" {
		home, _ := os.UserHomeDir()
		expDir = filepath.Join(home, ".functions")
	}
	expPath := expandPath(filePath)
	if expPath == "" {
		expPath = filepath.Join(expDir, "scripts", domain.GetAliasFileName(shellType))
	}
	return &Manager{
		functionsDir:     expDir,
		filePath:         expPath,
		shell:            shellType,
		functionAlias:    functionAlias,
		interactiveAlias: interactiveAlias,
		indexFolders:     indexFolders,
		shellAdapter:     shell.New(shellType),
		scanAll:          true,
	}
}

// FunctionsDir returns the functions directory.
func (m *Manager) FunctionsDir() string {
	return m.functionsDir
}

// Load reads all aliases and functions from .functions directory and any index folders.
func (m *Manager) Load() ([]domain.Alias, error) {
	var allAliases []domain.Alias
	seen := make(map[string]bool)

	// 1. Load every function file under the functions directory (e.g. ~/.functions)
	for _, fn := range m.loadFunctionFiles() {
		allAliases = append(allAliases, fn)
		seen[fn.Name] = true
	}

	// 2. Load from default alias file
	if _, err := os.Stat(m.filePath); err == nil {
		data, err := os.ReadFile(m.filePath)
		if err == nil {
			aliases, _ := m.parseShellScript(string(data))
			for _, al := range aliases {
				if !seen[al.Name] {
					al.Type = domain.TypeAlias
					allAliases = append(allAliases, al)
					seen[al.Name] = true
				}
			}
		}
	}

	// 3. Load from index folders
	for _, pattern := range m.indexFolders {
		matches, err := filepath.Glob(expandPath(pattern))
		if err != nil {
			continue
		}
		for _, match := range matches {
			if match == m.filePath {
				continue
			}
			info, err := os.Stat(match)
			if err != nil || info.IsDir() {
				continue
			}
			data, err := os.ReadFile(match)
			if err != nil {
				continue
			}
			fileManager := &Manager{filePath: match, shell: m.shell, functionsDir: m.functionsDir}
			aliases, err := fileManager.parseShellScript(string(data))
			if err == nil {
				for _, al := range aliases {
					if !seen[al.Name] {
						al.Type = domain.TypeAlias
						allAliases = append(allAliases, al)
						seen[al.Name] = true
					}
				}
			}
		}
	}

	return allAliases, nil
}

// loadFunctionFiles walks the functions directory recursively and returns an
// entry for every function file. The type is derived from the top-level
// folder (global, lib, scripts); files elsewhere are typed as TypeFunction
// (only included when scanAll is set). Symlinks (including a symlinked
// functions dir, e.g. from GNU stow) are followed. Barrel files (root index.*,
// scripts/aliases.*), the alias file, files matched by index_folders, hidden
// entries and compiled zsh files (*.zwc) are skipped.
func (m *Manager) loadFunctionFiles() []domain.Alias {
	var results []domain.Alias
	root := m.functionsDir
	if root == "" {
		return results
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return results
	}

	// Files matched by index_folders are alias files, parsed separately in Load.
	skip := map[string]bool{m.filePath: true}
	for _, pattern := range m.indexFolders {
		matches, _ := filepath.Glob(expandPath(pattern))
		for _, match := range matches {
			skip[match] = true
		}
	}

	visited := make(map[string]bool)
	var walk func(dir, rel string)
	walk = func(dir, rel string) {
		real, err := filepath.EvalSymlinks(dir)
		if err != nil || visited[real] {
			return
		}
		visited[real] = true

		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			path := filepath.Join(dir, name)
			info, err := os.Stat(path) // follows symlinks
			if err != nil {
				continue
			}
			entryRel := filepath.Join(rel, name)

			if info.IsDir() {
				if !m.scanAll && functionTypeForDir(entryRel) == domain.TypeFunction {
					continue
				}
				walk(path, entryRel)
				continue
			}
			if !info.Mode().IsRegular() || skip[path] || strings.HasSuffix(name, ".zwc") {
				continue
			}
			if isBarrelFile(rel, name) {
				continue
			}
			fnType := functionTypeForDir(rel)
			if !m.scanAll && fnType == domain.TypeFunction {
				continue
			}
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			results = append(results, m.parseFunctionFile(name, string(data), fnType, path))
		}
	}
	walk(root, ".")
	return results
}

// functionTypeForDir maps a directory (relative to the functions dir) to a function type.
func functionTypeForDir(relDir string) domain.FunctionType {
	top := strings.Split(filepath.ToSlash(relDir), "/")[0]
	switch top {
	case "global":
		return domain.TypeGlobal
	case "lib":
		return domain.TypeLib
	case "scripts":
		return domain.TypeScript
	default:
		return domain.TypeFunction
	}
}

// isBarrelFile reports whether a file is a barrel (a file that only sources others).
func isBarrelFile(relDir, name string) bool {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	switch filepath.ToSlash(relDir) {
	case ".":
		return base == "index"
	case "scripts":
		return base == "aliases"
	}
	return false
}

func (m *Manager) parseFunctionFile(filename string, content string, fnType domain.FunctionType, filePath string) domain.Alias {
	ext := filepath.Ext(filename)
	funcName := strings.TrimSuffix(filename, ext)
	description := ""
	aliasName := ""

	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "# Description:") {
			description = strings.TrimSpace(strings.TrimPrefix(line, "# Description:"))
		} else if strings.HasPrefix(line, "# Function:") {
			fnVal := strings.TrimSpace(strings.TrimPrefix(line, "# Function:"))
			if IsValidAlias(fnVal) {
				funcName = fnVal
			}
		} else if strings.HasPrefix(line, "# Script:") {
			scriptVal := strings.TrimSpace(strings.TrimPrefix(line, "# Script:"))
			if IsValidAlias(scriptVal) {
				funcName = scriptVal
			}
		} else if strings.HasPrefix(line, "# Alias:") {
			aliasName = strings.TrimSpace(strings.TrimPrefix(line, "# Alias:"))
		}
	}

	return domain.Alias{
		Name:        funcName,
		Value:       filePath,
		Description: description,
		SourceFile:  filePath,
		Type:        fnType,
		AliasName:   aliasName,
	}
}

// parseShellScript extracts aliases from shell script.
func (m *Manager) parseShellScript(content string) ([]domain.Alias, error) {
	var aliases []domain.Alias
	scanner := bufio.NewScanner(strings.NewReader(content))
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, val, desc, ok := parseAliasLine(line, m.shell)
		if ok {
			aliases = append(aliases, domain.Alias{
				Name:        name,
				Value:       val,
				Description: desc,
				SourceFile:  m.filePath,
				Type:        domain.TypeAlias,
				Line:        lineNo,
			})
		}
	}
	return aliases, scanner.Err()
}

func parseAliasLine(line, shellType string) (name, value, description string, ok bool) {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "alias ") {
		return "", "", "", false
	}

	content := strings.TrimPrefix(line, "alias ")
	content = strings.TrimSpace(content)

	parts := strings.SplitN(content, "=", 2)
	if len(parts) != 2 {
		return "", "", "", false
	}

	name = strings.TrimSpace(parts[0])
	rightSide := strings.TrimSpace(parts[1])

	var val, desc string
	if len(rightSide) > 0 && (rightSide[0] == '\'' || rightSide[0] == '"') {
		quoteChar := rightSide[0]
		escaped := false
		closingIdx := -1
		for i := 1; i < len(rightSide); i++ {
			if escaped {
				escaped = false
				continue
			}
			if rightSide[i] == '\\' {
				escaped = true
				continue
			}
			if rightSide[i] == quoteChar {
				closingIdx = i
				break
			}
		}

		if closingIdx != -1 {
			rawVal := rightSide[1:closingIdx]
			val = strings.ReplaceAll(rawVal, "\\"+string(quoteChar), string(quoteChar))

			afterQuote := rightSide[closingIdx+1:]
			if hashIdx := strings.Index(afterQuote, "#"); hashIdx != -1 {
				desc = strings.TrimSpace(afterQuote[hashIdx+1:])
			}
		} else {
			val = rightSide
		}
	} else {
		if hashIdx := strings.Index(rightSide, "#"); hashIdx != -1 {
			val = strings.TrimSpace(rightSide[:hashIdx])
			desc = strings.TrimSpace(rightSide[hashIdx+1:])
		} else {
			val = rightSide
		}
	}

	return name, val, desc, true
}

// Save writes the given list of aliases to the default alias file.
func (m *Manager) Save(aliases []domain.Alias) error {
	if err := os.MkdirAll(filepath.Dir(m.filePath), 0o755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	return m.generateShellScript(aliases)
}

func (m *Manager) generateShellScript(aliases []domain.Alias) error {
	var script strings.Builder

	script.WriteString("# Generated by function manager\n")
	script.WriteString("# Do not edit manually - changes will be overwritten\n\n")

	for _, al := range aliases {
		script.WriteString(m.formatSingleAlias(al))
	}

	return os.WriteFile(m.filePath, []byte(script.String()), 0o644)
}

func (m *Manager) formatSingleAlias(al domain.Alias) string {
	escapedVal := utils.EscapeAliasValue(al.Value)
	switch m.shell {
	case "nu", "nushell":
		if al.Description != "" {
			return fmt.Sprintf("alias %s = \"%s\" # %s\n", al.Name, escapedVal, al.Description)
		}
		return fmt.Sprintf("alias %s = \"%s\"\n", al.Name, escapedVal)
	default:
		if al.Description != "" {
			return fmt.Sprintf("alias %s=\"%s\" # %s\n", al.Name, escapedVal, al.Description)
		}
		return fmt.Sprintf("alias %s=\"%s\"\n", al.Name, escapedVal)
	}
}

//go:embed templates/function_wrapper.tmpl
var functionWrapperTemplate string

//go:embed templates/interactive_wrapper.tmpl
var interactiveWrapperTemplate string

func (m *Manager) generateFunctionWrapper(functionName string) string {
	tmpl, err := template.New("function_wrapper").Parse(functionWrapperTemplate)
	if err != nil {
		panic(err)
	}
	var builder strings.Builder
	data := struct {
		Shell        string
		FunctionName string
		FilePath     string
	}{
		Shell:        m.shell,
		FunctionName: functionName,
		FilePath:     m.filePath,
	}
	if err := tmpl.Execute(&builder, data); err != nil {
		panic(err)
	}
	return builder.String()
}

func (m *Manager) generateInteractiveWrapper(functionName string) string {
	tmpl, err := template.New("interactive_wrapper").Parse(interactiveWrapperTemplate)
	if err != nil {
		panic(err)
	}
	var builder strings.Builder

	targetFunction := "aliases"
	if m.functionAlias != "" && m.functionAlias != "false" && m.functionAlias != "true" {
		targetFunction = m.functionAlias
	}

	data := struct {
		Shell                 string
		FunctionName          string
		TargetFunction        string
		IsMainFunctionEnabled bool
		FilePath              string
	}{
		Shell:                 m.shell,
		FunctionName:          functionName,
		TargetFunction:        targetFunction,
		IsMainFunctionEnabled: m.functionAlias != "" && m.functionAlias != "false",
		FilePath:              m.filePath,
	}
	if err := tmpl.Execute(&builder, data); err != nil {
		panic(err)
	}
	return builder.String()
}

// WithTemplates sets the templates used to create function files, keyed by type.
func (m *Manager) WithTemplates(templates map[domain.FunctionType]string) *Manager {
	m.templates = templates
	return m
}

// FunctionPath returns the file path a function of the given type and name is stored at.
func (m *Manager) FunctionPath(fnType domain.FunctionType, name string) string {
	return filepath.Join(m.functionsDir, string(fnType), name+shell.GetFileExtension(m.shell))
}

// Add creates or updates an alias or function in its appropriate location.
//
//   - global: written to <functions>/global and sourced from the index barrel.
//   - lib: written to <functions>/lib with no other changes.
//   - script: written (executable) to <functions>/scripts and aliased in the
//     scripts alias file. The alias defaults to the script name.
func (m *Manager) Add(al domain.Alias) error {
	if !IsValidAlias(al.Name) {
		return ErrInvalidAlias
	}
	if IsReservedKeyword(al.Name) {
		return ErrReservedAlias
	}

	switch al.Type {
	case domain.TypeGlobal, domain.TypeLib, domain.TypeScript:
		if al.Type == domain.TypeScript && al.AliasName == "" {
			al.AliasName = al.Name
		}
		if al.AliasName != "" && !IsValidAlias(al.AliasName) {
			return ErrInvalidAlias
		}

		targetFile := m.FunctionPath(al.Type, al.Name)
		content, err := m.renderTemplate(al, targetFile)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(targetFile), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(targetFile, []byte(content), 0o755); err != nil {
			return err
		}
		// WriteFile keeps the mode of existing files; make sure scripts are executable.
		if err := os.Chmod(targetFile, 0o755); err != nil {
			return err
		}

		switch al.Type {
		case domain.TypeGlobal:
			return m.ensureIndexSource(targetFile)
		case domain.TypeScript:
			return m.writeAliasToFile(m.filePath, domain.Alias{
				Name:  al.AliasName,
				Value: targetFile,
				Type:  domain.TypeAlias,
			}, false)
		}
		return nil

	default: // domain.TypeAlias or unspecified
		existing, err := m.Get(al.Name)
		targetFile := m.filePath
		if err == nil && existing.SourceFile != "" && (existing.Type == domain.TypeAlias || existing.Type == "") {
			targetFile = existing.SourceFile
		}
		al.SourceFile = targetFile
		return m.writeAliasToFile(targetFile, al, false)
	}
}

// templateData is the data available to function templates.
type templateData struct {
	Name        string // function name
	UpperName   string // NAME uppercased with non [A-Z0-9_] replaced by _
	Description string
	AliasName   string
	Type        string // global, lib, script
	Shell       string
	Shebang     string // e.g. #!/usr/bin/env zsh
	FileName    string // e.g. name.zsh
	FilePath    string // absolute path of the created file
	SourcePath  string // FilePath with the home dir replaced by $HOME
}

var nonIdentChars = regexp.MustCompile(`[^A-Z0-9_]`)

func (m *Manager) renderTemplate(al domain.Alias, targetFile string) (string, error) {
	tmplContent, ok := m.templates[al.Type]
	if !ok || tmplContent == "" {
		return "", fmt.Errorf("no template configured for %s functions", al.Type.Label())
	}
	tmpl, err := template.New(string(al.Type)).Parse(tmplContent)
	if err != nil {
		return "", fmt.Errorf("invalid %s template: %w", al.Type.Label(), err)
	}

	data := templateData{
		Name:        al.Name,
		UpperName:   nonIdentChars.ReplaceAllString(strings.ToUpper(al.Name), "_"),
		Description: al.Description,
		AliasName:   al.AliasName,
		Type:        al.Type.Label(),
		Shell:       m.shell,
		Shebang:     shebang(m.shell),
		FileName:    filepath.Base(targetFile),
		FilePath:    targetFile,
		SourcePath:  homeRelative(targetFile),
	}
	var b strings.Builder
	if err := tmpl.Execute(&b, data); err != nil {
		return "", fmt.Errorf("failed to render %s template: %w", al.Type.Label(), err)
	}
	out := b.String()
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return out, nil
}

func shebang(shellType string) string {
	switch shellType {
	case "nu", "nushell":
		return "#!/usr/bin/env nu"
	case "fish", "zsh", "bash":
		return "#!/usr/bin/env " + shellType
	default:
		return "#!/bin/sh"
	}
}

// homeRelative replaces a leading home directory with $HOME.
func homeRelative(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if path == home {
		return "$HOME"
	}
	if strings.HasPrefix(path, home+string(filepath.Separator)) {
		return "$HOME" + strings.TrimPrefix(path, home)
	}
	return path
}

// IndexFile returns the index barrel path. An existing index.<shell ext> is
// preferred, then any other index.* file; otherwise index.<shell ext>.
func (m *Manager) IndexFile() string {
	preferred := filepath.Join(m.functionsDir, "index"+shell.GetFileExtension(m.shell))
	if _, err := os.Stat(preferred); err == nil {
		return preferred
	}
	matches, _ := filepath.Glob(filepath.Join(m.functionsDir, "index.*"))
	for _, match := range matches {
		if !strings.HasSuffix(match, ".zwc") {
			return match
		}
	}
	return preferred
}

// ensureIndexSource appends a source line for target to the index barrel,
// unless the index already references it.
func (m *Manager) ensureIndexSource(target string) error {
	indexFile := m.IndexFile()
	data, err := os.ReadFile(indexFile)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	content := string(data)
	for _, line := range strings.Split(content, "\n") {
		if m.lineSources(line, target) {
			return nil
		}
	}

	var b strings.Builder
	b.WriteString(content)
	if content == "" {
		b.WriteString(shebang(m.shell) + "\n\n")
	} else if !strings.HasSuffix(content, "\n") {
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "source \"%s\"\n", homeRelative(target))

	if err := os.MkdirAll(filepath.Dir(indexFile), 0o755); err != nil {
		return err
	}
	return os.WriteFile(indexFile, []byte(b.String()), 0o644)
}

// Get retrieves an alias or function by name.
func (m *Manager) Get(name string) (domain.Alias, error) {
	aliases, err := m.Load()
	if err != nil {
		return domain.Alias{}, err
	}

	for _, a := range aliases {
		if a.Name == name || (a.AliasName != "" && a.AliasName == name) {
			return a, nil
		}
	}

	return domain.Alias{}, ErrAliasNotFound
}

// RemoveResult describes what Remove changed.
type RemoveResult struct {
	Item           domain.Alias // the removed function or alias
	RemovedFile    string       // function file deleted (empty for plain aliases)
	IndexFile      string       // index barrel that was updated (empty if unchanged)
	IndexLines     int          // number of source lines removed from the index
	AliasFile      string       // alias file aliases were removed from
	RemovedAliases []string     // aliases removed from the alias file
}

// Delete removes an alias or function. See Remove.
func (m *Manager) Delete(name string) error {
	_, err := m.Remove(name)
	return err
}

// Remove deletes a function file (global, lib, script, or other function file)
// and updates the barrels: source lines referencing the file are removed from
// the index, and aliases pointing to it (or named in its "# Alias:" header) are
// removed from the scripts alias file. Plain aliases are removed from the file
// that defines them.
func (m *Manager) Remove(name string) (RemoveResult, error) {
	existing, err := m.Get(name)
	if err != nil {
		return RemoveResult{}, err
	}
	result := RemoveResult{Item: existing}

	if existing.SourceFile == "" || !existing.Type.IsFile() {
		targetFile := m.filePath
		if existing.SourceFile != "" {
			targetFile = existing.SourceFile
		}
		return result, m.writeAliasToFile(targetFile, existing, true)
	}

	target := existing.SourceFile
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return result, fmt.Errorf("failed to remove %s: %w", target, err)
	}
	result.RemovedFile = target

	indexFile, removed, err := m.removeIndexSources(target)
	if err != nil {
		return result, err
	}
	if removed > 0 {
		result.IndexFile, result.IndexLines = indexFile, removed
	}

	aliases, err := m.removeAliasesFor(target, existing.AliasName)
	if err != nil {
		return result, err
	}
	if len(aliases) > 0 {
		result.AliasFile, result.RemovedAliases = m.filePath, aliases
	}
	return result, nil
}

// removeIndexSources removes lines from the index barrel that source target.
func (m *Manager) removeIndexSources(target string) (string, int, error) {
	indexFile := m.IndexFile()
	data, err := os.ReadFile(indexFile)
	if os.IsNotExist(err) {
		return indexFile, 0, nil
	}
	if err != nil {
		return indexFile, 0, err
	}

	lines := strings.Split(string(data), "\n")
	kept := lines[:0]
	removed := 0
	for _, line := range lines {
		if m.lineSources(line, target) {
			removed++
			continue
		}
		kept = append(kept, line)
	}
	if removed == 0 {
		return indexFile, 0, nil
	}
	return indexFile, removed, os.WriteFile(indexFile, []byte(strings.Join(kept, "\n")), 0o644)
}

// removeAliasesFor removes aliases from the alias file whose value points to
// target, plus the alias named aliasName (if any).
func (m *Manager) removeAliasesFor(target, aliasName string) ([]string, error) {
	data, err := os.ReadFile(m.filePath)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	aliases, err := m.parseShellScript(string(data))
	if err != nil {
		return nil, err
	}

	var removed []string
	for _, a := range aliases {
		if (aliasName != "" && a.Name == aliasName) || m.valueReferences(a.Value, target) {
			if err := m.writeAliasToFile(m.filePath, domain.Alias{Name: a.Name}, true); err != nil {
				return removed, err
			}
			removed = append(removed, a.Name)
		}
	}
	return removed, nil
}

// lineSources reports whether a shell line sources target via `source <path>`
// or `. <path>`. Comments are ignored.
func (m *Manager) lineSources(line, target string) bool {
	for _, path := range m.sourcedPaths(line) {
		if m.samePath(path, target) {
			return true
		}
	}
	return false
}

// sourcedPaths returns the resolved paths a shell line sources via
// `source <path>` or `. <path>`. Comments are ignored, and dynamic paths
// (globs, command substitution) are skipped.
func (m *Manager) sourcedPaths(line string) []string {
	if i := strings.Index(line, " #"); i >= 0 {
		line = line[:i]
	}
	var paths []string
	fields := strings.Fields(line)
	for i := 0; i < len(fields)-1; i++ {
		if strings.HasPrefix(fields[i], "#") {
			break
		}
		if fields[i] != "source" && fields[i] != "." {
			continue
		}
		token := fields[i+1]
		if strings.ContainsAny(token, "*?[`") || strings.Contains(token, "$(") {
			continue
		}
		if path := m.resolveShellPath(token); path != "" {
			paths = append(paths, path)
		}
	}
	return paths
}

// resolveShellPath resolves a path as written in a shell file. Quotes are
// stripped, ~ and $HOME expand to the home dir, and any other variable (e.g.
// $func_path in an index barrel) is assumed to point at the functions dir
// unless it is set in the environment. Relative paths are resolved against
// the functions dir.
func (m *Manager) resolveShellPath(value string) string {
	value = strings.Trim(value, `"'`)
	if value == "" {
		return ""
	}
	home, _ := os.UserHomeDir()
	if value == "~" || strings.HasPrefix(value, "~/") {
		value = home + strings.TrimPrefix(value, "~")
	}
	value = os.Expand(value, func(key string) string {
		if key == "HOME" {
			return home
		}
		if v := os.Getenv(key); v != "" {
			return v
		}
		return m.functionsDir
	})
	if !filepath.IsAbs(value) {
		value = filepath.Join(m.functionsDir, value)
	}
	return filepath.Clean(value)
}

// samePath reports whether a and b refer to the same file, following symlinks.
func (m *Manager) samePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	a, b = filepath.Clean(a), filepath.Clean(b)
	if a == b {
		return true
	}
	ra, errA := realPath(a)
	rb, errB := realPath(b)
	return errA == nil && errB == nil && ra == rb
}

// realPath resolves symlinks in path. The file itself may not exist (e.g. it
// was just removed), so only its directory is resolved in that case.
func realPath(path string) (string, error) {
	if r, err := filepath.EvalSymlinks(path); err == nil {
		return r, nil
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, filepath.Base(path)), nil
}

// valueReferences reports whether an alias value runs target, either as the
// whole value or as one of its words (e.g. `zsh ~/.functions/scripts/x.zsh`).
func (m *Manager) valueReferences(value, target string) bool {
	if m.samePath(m.resolveShellPath(strings.TrimSpace(value)), target) {
		return true
	}
	for _, field := range strings.Fields(value) {
		if strings.ContainsAny(field, "/~$") && m.samePath(m.resolveShellPath(field), target) {
			return true
		}
	}
	return false
}

// UpdateFunction renames a function file and/or changes its description
// while keeping the rest of its contents. When the name changes:
//   - the file is renamed if its file name matches the old name,
//   - "# Function:"/"# Script:" headers, the function definition, and
//     in-file alias lines pointing to the old name are updated,
//   - index source lines and aliases pointing to the file follow the move,
//   - an alias named after the old name (the script default) is renamed.
func (m *Manager) UpdateFunction(name, newName, description string) (domain.Alias, error) {
	existing, err := m.Get(name)
	if err != nil {
		return domain.Alias{}, err
	}
	if !existing.Type.IsFile() || existing.SourceFile == "" {
		return domain.Alias{}, fmt.Errorf("'%s' is not a function file", name)
	}
	oldName := existing.Name
	if newName == "" {
		newName = oldName
	}
	if !IsValidAlias(newName) {
		return domain.Alias{}, ErrInvalidAlias
	}
	if IsReservedKeyword(newName) {
		return domain.Alias{}, ErrReservedAlias
	}

	oldPath := existing.SourceFile
	newPath := oldPath
	ext := filepath.Ext(oldPath)
	if newName != oldName && strings.TrimSuffix(filepath.Base(oldPath), ext) == oldName {
		newPath = filepath.Join(filepath.Dir(oldPath), newName+ext)
	}
	if newName != oldName {
		if other, err := m.Get(newName); err == nil && !m.samePath(other.SourceFile, oldPath) {
			return domain.Alias{}, fmt.Errorf("'%s' already exists", newName)
		}
		if newPath != oldPath {
			if _, err := os.Stat(newPath); err == nil {
				return domain.Alias{}, fmt.Errorf("%s already exists", newPath)
			}
		}
	}

	info, err := os.Stat(oldPath)
	if err != nil {
		return domain.Alias{}, err
	}
	data, err := os.ReadFile(oldPath)
	if err != nil {
		return domain.Alias{}, err
	}
	content := updateFunctionContent(string(data), oldName, newName, description)

	if newPath != oldPath {
		if err := os.Rename(oldPath, newPath); err != nil {
			return domain.Alias{}, err
		}
	}
	if err := os.WriteFile(newPath, []byte(content), info.Mode().Perm()); err != nil {
		return domain.Alias{}, err
	}

	if newPath != oldPath {
		if err := m.moveIndexSources(oldPath, newPath); err != nil {
			return domain.Alias{}, err
		}
	}
	if err := m.updateAliasesFor(oldPath, newPath, oldName, newName); err != nil {
		return domain.Alias{}, err
	}
	return m.Get(newName)
}

var (
	headerNameRe = regexp.MustCompile(`^(\s*#\s*(?:Function|Script|Alias):\s*)(\S+)(\s*)$`)
	descHeaderRe = regexp.MustCompile(`^(\s*#\s*Description:)(.*)$`)
	nameHeaderRe = regexp.MustCompile(`^\s*#\s*(?:Function|Script):`)
)

// updateFunctionContent applies a rename and description change to file content.
func updateFunctionContent(content, oldName, newName, description string) string {
	lines := strings.Split(content, "\n")
	var defRe, aliasRe *regexp.Regexp
	if newName != oldName {
		q := regexp.QuoteMeta(oldName)
		defRe = regexp.MustCompile(`^(\s*(?:function\s+)?)` + q + `(\s*\(\)|\s*\{|\s*$)`)
		aliasRe = regexp.MustCompile(`^(\s*alias\s+[^=\s]+=)(["']?)` + q + `(["']?\s*(?:#.*)?)$`)
	}

	descDone := false
	headerIdx := -1
	for i, line := range lines {
		if nameHeaderRe.MatchString(line) && headerIdx < 0 {
			headerIdx = i
		}
		if match := descHeaderRe.FindStringSubmatch(line); match != nil && !descDone {
			if strings.TrimSpace(match[2]) != description {
				lines[i] = strings.TrimRight(match[1]+" "+description, " ")
			}
			descDone = true
			continue
		}
		if newName == oldName {
			continue
		}
		if match := headerNameRe.FindStringSubmatch(line); match != nil && match[2] == oldName {
			lines[i] = match[1] + newName + match[3]
			continue
		}
		if defRe.MatchString(line) {
			lines[i] = defRe.ReplaceAllString(line, "${1}"+newName+"${2}")
			continue
		}
		if aliasRe.MatchString(line) {
			lines[i] = aliasRe.ReplaceAllString(line, "${1}${2}"+newName+"${3}")
		}
	}

	if !descDone && description != "" {
		insertAt := 0
		if headerIdx >= 0 {
			insertAt = headerIdx + 1
		} else if len(lines) > 0 && strings.HasPrefix(lines[0], "#!") {
			insertAt = 1
		}
		lines = append(lines[:insertAt], append([]string{"# Description: " + description}, lines[insertAt:]...)...)
	}
	return strings.Join(lines, "\n")
}

// moveIndexSources rewrites index source lines for oldPath to point at newPath,
// keeping the original path style (e.g. $func_path/...).
func (m *Manager) moveIndexSources(oldPath, newPath string) error {
	indexFile := m.IndexFile()
	data, err := os.ReadFile(indexFile)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	changed := false
	for i, line := range lines {
		if m.lineSources(line, oldPath) {
			lines[i] = m.replacePathTokens(line, oldPath, newPath)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return os.WriteFile(indexFile, []byte(strings.Join(lines, "\n")), 0o644)
}

// updateAliasesFor points aliases at newPath and renames the alias named
// oldName (if it points to the file or is the file's default alias).
func (m *Manager) updateAliasesFor(oldPath, newPath, oldName, newName string) error {
	data, err := os.ReadFile(m.filePath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	aliases, err := m.parseShellScript(string(data))
	if err != nil {
		return err
	}
	changed := false
	for i, a := range aliases {
		if !m.valueReferences(a.Value, oldPath) {
			continue
		}
		if newPath != oldPath {
			aliases[i].Value = m.replacePathTokens(a.Value, oldPath, newPath)
		}
		if a.Name == oldName && newName != oldName {
			aliases[i].Name = newName
		}
		changed = true
	}
	if !changed {
		return nil
	}
	return m.generateShellScript(aliases)
}

// replacePathTokens replaces words in s that resolve to oldPath, swapping the
// file name so the original style ($HOME, $func_path, ...) is kept.
func (m *Manager) replacePathTokens(s, oldPath, newPath string) string {
	oldBase, newBase := filepath.Base(oldPath), filepath.Base(newPath)
	fields := strings.Fields(s)
	for _, field := range fields {
		if !m.samePath(m.resolveShellPath(field), oldPath) {
			continue
		}
		trimmed := strings.Trim(field, `"'`)
		if !strings.HasSuffix(trimmed, oldBase) {
			continue
		}
		replacement := strings.Replace(field, trimmed, strings.TrimSuffix(trimmed, oldBase)+newBase, 1)
		s = strings.Replace(s, field, replacement, 1)
	}
	if m.samePath(m.resolveShellPath(strings.TrimSpace(s)), oldPath) {
		return newPath
	}
	return s
}

// SyncPlan lists the barrel changes needed to bring the functions dir in sync.
type SyncPlan struct {
	IndexFile      string
	MissingSources []string       // files to source in the index (globals, alias file)
	StaleSources   []StaleSource  // index lines sourcing files that no longer exist
	MissingAliases []domain.Alias // aliases to create for scripts without one
	StaleAliases   []domain.Alias // aliases pointing to files that no longer exist
	Conflicts      []string       // scripts whose default alias name is already taken
}

// StaleSource is an index line that sources a removed file.
type StaleSource struct {
	Line int    // 0-based line number in the index file
	Text string // the line as written
	Path string // the resolved missing path
}

// IsEmpty reports whether nothing needs to change.
func (p SyncPlan) IsEmpty() bool {
	return len(p.MissingSources) == 0 && len(p.StaleSources) == 0 &&
		len(p.MissingAliases) == 0 && len(p.StaleAliases) == 0
}

// PlanSync compares the files in the functions dir with the barrels:
//   - global files and the scripts alias file must be sourced in the index,
//   - index lines sourcing missing files inside the functions dir are stale,
//   - every script needs an alias in the alias file (named by its "# Alias:"
//     header, else the script name),
//   - aliases pointing to missing files inside the functions dir are stale.
func (m *Manager) PlanSync() (SyncPlan, error) {
	plan := SyncPlan{IndexFile: m.IndexFile()}

	indexLines, err := readLines(plan.IndexFile)
	if err != nil {
		return plan, err
	}
	aliases, err := m.readAliasFile()
	if err != nil {
		return plan, err
	}

	var globals, scripts []domain.Alias
	for _, fn := range m.loadFunctionFiles() {
		switch fn.Type {
		case domain.TypeGlobal:
			globals = append(globals, fn)
		case domain.TypeScript:
			scripts = append(scripts, fn)
		}
	}

	// Scripts without an alias.
	taken := map[string]bool{}
	for _, a := range aliases {
		taken[a.Name] = true
	}
	for _, script := range scripts {
		hasAlias := false
		for _, a := range aliases {
			if m.valueReferences(a.Value, script.SourceFile) {
				hasAlias = true
				break
			}
		}
		if hasAlias {
			continue
		}
		name := script.AliasName
		if !IsValidAlias(name) {
			name = strings.TrimSuffix(filepath.Base(script.SourceFile), filepath.Ext(script.SourceFile))
		}
		if taken[name] || !IsValidAlias(name) || IsReservedKeyword(name) {
			plan.Conflicts = append(plan.Conflicts, script.SourceFile)
			continue
		}
		taken[name] = true
		plan.MissingAliases = append(plan.MissingAliases, domain.Alias{
			Name: name, Value: script.SourceFile, Type: domain.TypeAlias,
		})
	}

	// Aliases pointing to removed files.
	for _, a := range aliases {
		if m.referencesMissingFile(a.Value) {
			plan.StaleAliases = append(plan.StaleAliases, a)
		}
	}

	// Index: missing sources.
	required := make([]string, 0, len(globals)+1)
	for _, g := range globals {
		required = append(required, g.SourceFile)
	}
	if _, err := os.Stat(m.filePath); err == nil || len(plan.MissingAliases) > 0 {
		required = append(required, m.filePath)
	}
	for _, path := range required {
		sourced := false
		for _, line := range indexLines {
			if m.lineSources(line, path) {
				sourced = true
				break
			}
		}
		if !sourced {
			plan.MissingSources = append(plan.MissingSources, path)
		}
	}

	// Index: stale sources.
	for i, line := range indexLines {
		for _, path := range m.sourcedPaths(line) {
			if m.isMissingManagedFile(path) {
				plan.StaleSources = append(plan.StaleSources, StaleSource{Line: i, Text: line, Path: path})
				break
			}
		}
	}

	return plan, nil
}

// ApplySync applies plan. Missing sources and aliases are always added; only
// the given stale sources and stale aliases (by name) are removed.
func (m *Manager) ApplySync(plan SyncPlan, removeSources []StaleSource, removeAliases []string) error {
	if len(plan.MissingAliases) > 0 || len(removeAliases) > 0 {
		aliases, err := m.readAliasFile()
		if err != nil {
			return err
		}
		drop := map[string]bool{}
		for _, name := range removeAliases {
			drop[name] = true
		}
		kept := aliases[:0]
		for _, a := range aliases {
			if !drop[a.Name] {
				kept = append(kept, a)
			}
		}
		kept = append(kept, plan.MissingAliases...)
		if err := os.MkdirAll(filepath.Dir(m.filePath), 0o755); err != nil {
			return err
		}
		if err := m.generateShellScript(kept); err != nil {
			return err
		}
	}

	if len(removeSources) > 0 {
		lines, err := readLines(plan.IndexFile)
		if err != nil {
			return err
		}
		drop := map[int]bool{}
		for _, stale := range removeSources {
			if stale.Line < len(lines) && lines[stale.Line] == stale.Text {
				drop[stale.Line] = true
			}
		}
		kept := make([]string, 0, len(lines))
		for i, line := range lines {
			if !drop[i] {
				kept = append(kept, line)
			}
		}
		if err := os.WriteFile(plan.IndexFile, []byte(strings.Join(kept, "\n")), 0o644); err != nil {
			return err
		}
	}

	for _, path := range plan.MissingSources {
		if err := m.ensureIndexSource(path); err != nil {
			return err
		}
	}
	return nil
}

// readAliasFile parses the scripts alias file (empty if it does not exist).
func (m *Manager) readAliasFile() ([]domain.Alias, error) {
	data, err := os.ReadFile(m.filePath)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return m.parseShellScript(string(data))
}

// referencesMissingFile reports whether an alias value runs a file inside the
// functions dir that no longer exists.
func (m *Manager) referencesMissingFile(value string) bool {
	value = strings.TrimSpace(value)
	if looksLikePath(value) && m.isMissingManagedFile(m.resolveShellPath(value)) {
		return true
	}
	for _, field := range strings.Fields(value) {
		if looksLikePath(field) && m.isMissingManagedFile(m.resolveShellPath(field)) {
			return true
		}
	}
	return false
}

// looksLikePath reports whether a word is an absolute, home, or variable-based
// path (relative words like "a/b" or "--flag=x/y" are not treated as paths).
func looksLikePath(word string) bool {
	word = strings.TrimLeft(word, `"'`)
	if word == "" || strings.ContainsAny(word, "*?[`") || strings.Contains(word, "$(") {
		return false
	}
	return strings.HasPrefix(word, "/") || strings.HasPrefix(word, "~") || strings.HasPrefix(word, "$")
}

// isMissingManagedFile reports whether path is inside the functions dir and does not exist.
func (m *Manager) isMissingManagedFile(path string) bool {
	if path == "" {
		return false
	}
	rel, err := filepath.Rel(m.functionsDir, path)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return false
	}
	_, err = os.Stat(path)
	return os.IsNotExist(err)
}

func readLines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return strings.Split(string(data), "\n"), nil
}

// RunScript executes a script by name with given arguments.
func (m *Manager) RunScript(scriptName string, args []string) error {
	aliases, err := m.Load()
	if err == nil {
		for _, a := range aliases {
			if a.Type == domain.TypeScript && (a.Name == scriptName || a.AliasName == scriptName) {
				cmd := exec.Command(a.SourceFile, args...)
				cmd.Stdin = os.Stdin
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				return cmd.Run()
			}
		}
	}

	scriptsDir := filepath.Join(m.functionsDir, "scripts")
	matches, _ := filepath.Glob(filepath.Join(scriptsDir, scriptName+"*"))
	for _, match := range matches {
		base := filepath.Base(match)
		if strings.HasPrefix(base, "aliases.") {
			continue
		}
		if base == scriptName || strings.TrimSuffix(base, filepath.Ext(base)) == scriptName {
			cmd := exec.Command(match, args...)
			cmd.Stdin = os.Stdin
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			return cmd.Run()
		}
	}

	return fmt.Errorf("script '%s' not found", scriptName)
}

// Exists checks if an alias or function exists.
func (m *Manager) Exists(name string) (bool, error) {
	_, err := m.Get(name)
	if err == ErrAliasNotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (m *Manager) writeAliasToFile(targetFile string, al domain.Alias, isDelete bool) error {
	targetFile = expandPath(targetFile)

	if err := os.MkdirAll(filepath.Dir(targetFile), 0o755); err != nil {
		return err
	}

	if targetFile == m.filePath {
		// Read the alias file directly: Load() dedupes by name, which would drop
		// script aliases that share their script's name.
		var aliases []domain.Alias
		if data, err := os.ReadFile(m.filePath); err == nil {
			aliases, err = m.parseShellScript(string(data))
			if err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		var fileAliases []domain.Alias
		found := false
		for _, a := range aliases {
			if a.Name == al.Name {
				if isDelete {
					continue
				}
				a = al
				found = true
			}
			fileAliases = append(fileAliases, a)
		}
		if !found && !isDelete {
			fileAliases = append(fileAliases, al)
		}
		return m.generateShellScript(fileAliases)
	}

	if _, err := os.Stat(targetFile); os.IsNotExist(err) {
		if isDelete {
			return nil
		}
		line := m.formatSingleAlias(al)
		return os.WriteFile(targetFile, []byte(line), 0o644)
	}

	data, err := os.ReadFile(targetFile)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	found := false
	for i, line := range lines {
		name, _, _, ok := parseAliasLine(line, m.shell)
		if ok && name == al.Name {
			if isDelete {
				lines = append(lines[:i], lines[i+1:]...)
			} else {
				lines[i] = strings.TrimSuffix(m.formatSingleAlias(al), "\n")
			}
			found = true
			break
		}
	}

	if !found && !isDelete {
		if len(lines) > 0 && lines[len(lines)-1] != "" {
			lines = append(lines, "")
		}
		lines = append(lines, strings.TrimSuffix(m.formatSingleAlias(al), "\n"))
	}

	return os.WriteFile(targetFile, []byte(strings.Join(lines, "\n")), 0o644)
}

func expandPath(value string) string {
	expanded := os.ExpandEnv(value)
	if expanded == "" {
		return expanded
	}
	if expanded == "~" {
		if home, err := os.UserHomeDir(); err == nil {
			return home
		}
		return expanded
	}
	if strings.HasPrefix(expanded, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimPrefix(expanded, "~/"))
		}
	}
	return expanded
}

func GenerateAlias(path string, separator string, lowercase bool, partLength int) string {
	return utils.GenerateAlias(path, separator, lowercase, partLength)
}
