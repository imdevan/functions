package alias

import (
	"os"
	"regexp"
	"strings"

	"github.com/funcs/internal/domain"
)

var (
	// function name, function name(), function name ()
	keywordDefRe = regexp.MustCompile(`^\s*(?:function|def)\s+([A-Za-z_][\w:.-]*)\s*(?:\(\s*\))?`)
	// name(), name ()
	parenDefRe = regexp.MustCompile(`^\s*([A-Za-z_][\w:.-]*)\s*\(\s*\)`)
	// alias name="target ..." / alias name='target' / alias name=target
	aliasRe = regexp.MustCompile(`^\s*alias\s+([^=\s]+)=["']?([^\s"';]+)`)
	// "# Key: value" metadata lines in a comment block
	commentKeyRe = regexp.MustCompile(`^(Function|Script|Alias|Usage|Description|Example|Examples|Args|Arguments)\s*:\s*(.*)$`)
)

// Definitions returns the shell functions defined in a function file.
// Scripts are executables rather than collections of functions, so they
// (and aliases) return nil, as do files that cannot be read.
func (m *Manager) Definitions(a domain.Alias) []domain.Definition {
	switch a.Type {
	case domain.TypeGlobal, domain.TypeLib, domain.TypeFunction:
	default:
		return nil
	}
	if a.SourceFile == "" {
		return nil
	}
	data, err := os.ReadFile(a.SourceFile)
	if err != nil {
		return nil
	}
	return ParseDefinitions(string(data))
}

// ParseDefinitions finds top-level function definitions in shell source.
// Each gets the line span of its body, the comment above it as a
// description, and the names of aliases in the file that call it.
func ParseDefinitions(content string) []domain.Definition {
	lines := strings.Split(content, "\n")
	var defs []domain.Definition
	byName := map[string]int{}

	depth := 0
	current := -1 // index in defs of the function whose body is open
	for i, line := range lines {
		code := stripComment(line)
		if depth == 0 {
			if name := definitionName(code); name != "" {
				defs = append(defs, domain.Definition{
					Name:        name,
					Line:        i + 1,
					EndLine:     i + 1,
					Description: commentAbove(lines, i),
				})
				byName[name] = len(defs) - 1
				current = len(defs) - 1
			}
		}
		depth += strings.Count(code, "{") - strings.Count(code, "}")
		if depth < 0 {
			depth = 0
		}
		if current >= 0 {
			defs[current].EndLine = i + 1
			if depth == 0 {
				current = -1
			}
		}
	}

	for _, line := range lines {
		m := aliasRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if idx, ok := byName[m[2]]; ok {
			defs[idx].Aliases = append(defs[idx].Aliases, m[1])
		}
	}
	return defs
}

func definitionName(code string) string {
	if m := keywordDefRe.FindStringSubmatch(code); m != nil {
		return m[1]
	}
	if m := parenDefRe.FindStringSubmatch(code); m != nil {
		return m[1]
	}
	return ""
}

// stripComment drops a trailing "# comment" (a # at the start of the line
// or after whitespace) so braces inside comments aren't counted.
func stripComment(line string) string {
	trimmed := strings.TrimLeft(line, " \t")
	if strings.HasPrefix(trimmed, "#") {
		return ""
	}
	if idx := strings.Index(line, " #"); idx >= 0 {
		return line[:idx]
	}
	return line
}

// commentAbove returns a description from the comment block directly above
// line i: the "Description:" value (or the line after an empty one), else
// the first plain comment line.
func commentAbove(lines []string, i int) string {
	start := i
	for start > 0 && strings.HasPrefix(strings.TrimSpace(lines[start-1]), "#") {
		start--
	}
	var block []string
	for _, l := range lines[start:i] {
		text := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "#"))
		if strings.HasPrefix(text, "!") { // shebang
			continue
		}
		block = append(block, text)
	}
	for j, text := range block {
		m := commentKeyRe.FindStringSubmatch(text)
		if m == nil || m[1] != "Description" {
			continue
		}
		if desc := strings.TrimSpace(m[2]); desc != "" {
			return desc
		}
		if j+1 < len(block) && commentKeyRe.FindStringSubmatch(block[j+1]) == nil {
			return block[j+1]
		}
	}
	for _, text := range block {
		if text != "" && commentKeyRe.FindStringSubmatch(text) == nil {
			return text
		}
	}
	return ""
}
