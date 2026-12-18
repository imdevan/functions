package domain

import (
	"fmt"
	"strings"
)

type FunctionType string

const (
	TypeGlobal FunctionType = "global"
	TypeLib    FunctionType = "lib"
	TypeScript FunctionType = "scripts"
	TypeAlias  FunctionType = "alias"
	// TypeFunction is a function file in the functions dir outside of global, lib, or scripts.
	TypeFunction FunctionType = "function"
)

// FileTypes lists the function types that can be created with `add`, in display order.
var FileTypes = []FunctionType{TypeGlobal, TypeLib, TypeScript}

// ParseFunctionType converts user input (e.g. "script", "scripts", "s", "global",
// "g", "lib", "l") to a FunctionType. Empty input returns TypeScript.
func ParseFunctionType(value string) (FunctionType, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "s", "script", "scripts":
		return TypeScript, nil
	case "g", "global":
		return TypeGlobal, nil
	case "l", "lib":
		return TypeLib, nil
	}
	return "", fmt.Errorf("invalid function type %q (expected global, lib, or script)", value)
}

// Label returns the singular, user-facing name of the type.
func (t FunctionType) Label() string {
	if t == TypeScript {
		return "script"
	}
	return string(t)
}

// IsFile reports whether the type is backed by its own file in the functions dir.
func (t FunctionType) IsFile() bool {
	switch t {
	case TypeGlobal, TypeLib, TypeScript, TypeFunction:
		return true
	}
	return false
}

// Alias represents a command alias or function with metadata.
type Alias struct {
	Name        string       `toml:"name"`
	Value       string       `toml:"value"`
	Description string       `toml:"description,omitempty"`
	SourceFile  string       `toml:"source_file,omitempty"`
	Type        FunctionType `toml:"type,omitempty"`
	AliasName   string       `toml:"alias_name,omitempty"`
	// Line is the 1-indexed line of the definition in SourceFile (0 when
	// the whole file is the definition).
	Line int `toml:"-"`
	// EndLine is the last line of the definition (0 or Line for one line).
	EndLine int `toml:"-"`
}

// Definition is a shell function defined inside a function file.
type Definition struct {
	Name string
	// Line and EndLine are the 1-indexed span of the definition.
	Line, EndLine int
	// Description comes from the comment block above the definition.
	Description string
	// Aliases are the names of aliases in the same file that call it.
	Aliases []string
}
