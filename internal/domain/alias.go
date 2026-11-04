package domain

type FunctionType string

const (
	TypeGlobal FunctionType = "global"
	TypeLib    FunctionType = "lib"
	TypeScript FunctionType = "scripts"
	TypeAlias  FunctionType = "alias"
	// TypeFunction is a function file in the functions dir outside of global, lib, or scripts.
	TypeFunction FunctionType = "function"
)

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
}
