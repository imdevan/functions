package alias

import (
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/funcs/internal/domain"
)

// argRefRe matches shell references to positional arguments: $1..$9, ${1},
// $@, $*, $#, ${@...}, and fish's $argv.
var argRefRe = regexp.MustCompile(`\$(?:[1-9@*#]|\{[1-9@*#]|argv\b)`)

// RunTarget is something the interactive list can run: an alias, a file, or
// a function defined inside a file.
type RunTarget struct {
	Alias domain.Alias
	// Def is the function to call inside Alias.SourceFile; nil runs the
	// alias value or the file itself.
	Def *domain.Definition
}

// Name is the name the target is run by.
func (t RunTarget) Name() string {
	if t.Def != nil {
		return t.Def.Name
	}
	return t.Alias.Name
}

// ArgsInfo reports whether the target reads positional arguments, and the
// "# Usage:" / "# Args:" hint from its comment header when there is one.
//
// Detection is static: the function body (or, for a script or a file
// without functions, the whole file) is scanned for $1, $@, $*, $#, and
// $argv outside of comments. Aliases always accept trailing arguments but
// never need them, so they report false.
func ArgsInfo(t RunTarget) (needsArgs bool, usage string) {
	if t.Alias.Type == domain.TypeAlias || t.Alias.SourceFile == "" {
		return false, ""
	}
	data, err := os.ReadFile(t.Alias.SourceFile)
	if err != nil {
		return false, ""
	}
	lines := strings.Split(string(data), "\n")

	start, end := 0, len(lines)
	header := leadingCommentEnd(lines)
	if t.Def != nil {
		start = max(t.Def.Line-1, 0)
		end = min(t.Def.EndLine, len(lines))
		header = start
		for header > 0 && strings.HasPrefix(strings.TrimSpace(lines[header-1]), "#") {
			header--
		}
		usage = commentField(lines[header:start], "Usage", "Args", "Arguments")
	} else {
		usage = commentField(lines[:header], "Usage", "Args", "Arguments")
	}

	for _, line := range lines[start:end] {
		if argRefRe.MatchString(stripComment(line)) {
			needsArgs = true
			break
		}
	}
	// A usage line mentioning arguments counts even when the body only
	// passes them along indirectly.
	if usage != "" && !needsArgs {
		needsArgs = strings.ContainsAny(usage, "<[")
	}
	return needsArgs, usage
}

// leadingCommentEnd returns the index after the file's leading comment
// block (shebang included).
func leadingCommentEnd(lines []string) int {
	i := 0
	for i < len(lines) {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			break
		}
		i++
	}
	return i
}

// commentField returns the value of the first "# Key: value" line in block
// whose key is one of keys.
func commentField(block []string, keys ...string) string {
	for _, l := range block {
		text := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "#"))
		m := commentKeyRe.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		for _, k := range keys {
			if m[1] == k && strings.TrimSpace(m[2]) != "" {
				return strings.TrimSpace(m[2])
			}
		}
	}
	return ""
}

// RunCode builds the shell code that runs t with args appended verbatim.
// args is shell syntax: quoting, globs, and $VARS work as at a prompt.
//
//   - alias:            <value> <args>
//   - function in file: source <index>; source <file>; <name> <args>
//   - script / file:    <file> <args> (via the shell when not executable)
//
// The functions index is sourced first (when it exists) so a function can
// call the globals it would see in an interactive shell.
func (m *Manager) RunCode(t RunTarget, args string) string {
	src := "source"
	if m.shell == "sh" {
		src = "."
	}
	quote := posixQuote
	if m.shell == "fish" {
		quote = fishQuote
	}
	args = strings.TrimSpace(args)
	withArgs := func(s string) string {
		if args == "" {
			return s
		}
		return s + " " + args
	}

	var lines []string
	switch {
	case t.Alias.Type == domain.TypeAlias:
		lines = append(lines, m.indexPrelude(src, quote)...)
		lines = append(lines, withArgs(t.Alias.Value))
	case t.Def != nil:
		lines = append(lines, m.indexPrelude(src, quote)...)
		lines = append(lines, src+" "+quote(t.Alias.SourceFile))
		lines = append(lines, withArgs(t.Def.Name))
	default:
		run := quote(t.Alias.SourceFile)
		if !isExecutable(t.Alias.SourceFile) {
			run = m.shellBinary() + " " + run
		}
		lines = append(lines, withArgs(run))
	}
	return strings.Join(lines, "\n")
}

// RunCmd builds the command that runs t with args (see RunCode). Its
// stdio is unset.
func (m *Manager) RunCmd(t RunTarget, args string) *exec.Cmd {
	return exec.Command(m.shellBinary(), "-c", m.RunCode(t, args))
}

// CommandLine is how running t with args reads at a prompt.
func CommandLine(t RunTarget, args string) string {
	return strings.TrimSpace(t.Name() + " " + strings.TrimSpace(args))
}

func (m *Manager) indexPrelude(src string, quote func(string) string) []string {
	if m.functionsDir == "" {
		return nil
	}
	index := m.IndexFile()
	if _, err := os.Stat(index); err != nil {
		return nil
	}
	return []string{src + " " + quote(index)}
}

// shellBinary is the shell used to run targets: the configured shell, or sh.
func (m *Manager) shellBinary() string {
	switch m.shell {
	case "":
		return "sh"
	case "nushell":
		return "nu"
	}
	return m.shell
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}

func posixQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func fishQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return "'" + strings.ReplaceAll(s, "'", `\'`) + "'"
}
