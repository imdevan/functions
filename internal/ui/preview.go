package ui

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"unicode"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/funcs/internal/domain"
	"github.com/funcs/internal/utils"
)

// previewHeaderHeight is the number of lines above the viewport.
const previewHeaderHeight = 3

// tabWidth is how many spaces a tab expands to in the preview.
const tabWidth = 4

// Preview shows the file that defines a function or alias in a bubbles
// viewport, with the definition highlighted and scrolled into view.
type Preview struct {
	viewport viewport.Model
	theme    Theme
	item     *domain.Alias
	width    int
	height   int
	// HighlightStart and HighlightEnd are the 1-indexed highlighted lines
	// (0 when nothing is highlighted).
	HighlightStart, HighlightEnd int
	// query is the search term, highlighted in addition to the name.
	query    string
	files    map[string][]string
	readFile func(string) ([]string, error)
}

// NewPreview creates an empty preview pane.
func NewPreview(theme Theme) Preview {
	vp := viewport.New(0, 0)
	vp.SetHorizontalStep(tabWidth)
	return Preview{
		viewport: vp,
		theme:    theme,
		files:    map[string][]string{},
		readFile: readTextLines,
	}
}

// SetSize sets the outer size of the pane, header included.
func (p *Preview) SetSize(width, height int) {
	p.width, p.height = width, height
	p.viewport.Width = width
	p.viewport.Height = max(height-previewHeaderHeight, 1)
	p.render()
}

// SetItem shows a new function or alias, reusing cached file contents.
func (p *Preview) SetItem(a *domain.Alias) {
	if a != nil && p.item != nil && *a == *p.item {
		return
	}
	p.item = a
	p.render()
}

// Invalidate drops cached file contents, e.g. after the files changed.
func (p *Preview) Invalidate() {
	p.files = map[string][]string{}
	p.render()
}

// SetQuery sets the search term to highlight alongside the name. The scroll
// position is kept so typing doesn't jump the view.
func (p *Preview) SetQuery(q string) {
	q = strings.TrimSpace(q)
	if q == p.query {
		return
	}
	p.query = q
	if p.item == nil {
		return
	}
	offset := p.viewport.YOffset
	p.render()
	p.viewport.SetYOffset(offset)
}

// Width is the pane width.
func (p Preview) Width() int { return p.width }

// Item returns the function or alias being previewed.
func (p Preview) Item() *domain.Alias { return p.item }

// Update forwards scrolling keys to the viewport.
func (p Preview) Update(msg tea.Msg) (Preview, tea.Cmd) {
	var cmd tea.Cmd
	p.viewport, cmd = p.viewport.Update(msg)
	return p, cmd
}

// ScrollDown scrolls the preview down n lines (negative scrolls up).
func (p *Preview) ScrollDown(n int) {
	if n < 0 {
		p.viewport.ScrollUp(-n)
		return
	}
	p.viewport.ScrollDown(n)
}

// HalfPage returns half the viewport height, for half-page scrolling.
func (p Preview) HalfPage() int { return max(p.viewport.Height/2, 1) }

// YOffset is the first visible content line (0-indexed).
func (p Preview) YOffset() int { return p.viewport.YOffset }

// View renders the header and the viewport.
func (p Preview) View() string {
	return p.header() + "\n" + p.viewport.View()
}

func (p Preview) header() string {
	if p.item == nil {
		return lipgloss.NewStyle().Foreground(p.theme.Muted).Render("Nothing selected") + "\n\n"
	}
	a := p.item
	name := lipgloss.NewStyle().Foreground(p.theme.Headings).Bold(true).Render(a.Name)
	title := name + "  " + BadgeStyle(p.theme, a.Type).Render(TypeLabel(a.Type))
	if a.AliasName != "" && a.Type != domain.TypeAlias {
		title += lipgloss.NewStyle().Foreground(p.theme.Muted).Render("  alias " + a.AliasName)
	}
	location := utils.DisplayPath(a.SourceFile)
	if a.Line > 0 {
		location += fmt.Sprintf(":%d", a.Line)
	}
	if a.Description != "" {
		location = a.Description + " · " + location
	}
	muted := lipgloss.NewStyle().Foreground(p.theme.Muted).MaxWidth(max(p.width, 1))
	return lipgloss.NewStyle().MaxWidth(max(p.width, 1)).Render(title) + "\n" +
		muted.Render(location) + "\n" +
		muted.Render(strings.Repeat("─", max(p.width, 1)))
}

// render rebuilds the viewport content for the current item and scrolls
// the highlighted definition into view.
func (p *Preview) render() {
	p.HighlightStart, p.HighlightEnd = 0, 0
	if p.item == nil {
		p.viewport.SetContent("")
		return
	}
	a := *p.item
	if a.SourceFile == "" {
		p.viewport.SetContent(p.details(a, errors.New("no source file")))
		p.viewport.GotoTop()
		return
	}
	lines, err := p.lines(a.SourceFile)
	if err != nil {
		p.viewport.SetContent(p.details(a, err))
		p.viewport.GotoTop()
		return
	}
	if a.Line > 0 && a.Line <= len(lines) {
		p.HighlightStart, p.HighlightEnd = a.Line, min(max(a.EndLine, a.Line), len(lines))
	}
	p.viewport.SetContent(p.renderLines(lines))
	p.viewport.SetXOffset(0)
	if p.HighlightStart > 0 {
		// Keep a little context above the definition.
		p.viewport.SetYOffset(max(p.HighlightStart-1-p.viewport.Height/4, 0))
	} else {
		p.viewport.GotoTop()
	}
}

func (p *Preview) lines(path string) ([]string, error) {
	if lines, ok := p.files[path]; ok {
		return lines, nil
	}
	lines, err := p.readFile(path)
	if err != nil {
		return nil, err
	}
	p.files[path] = lines
	return lines, nil
}

func (p Preview) renderLines(lines []string) string {
	digits := len(fmt.Sprint(len(lines)))
	gutter := lipgloss.NewStyle().Foreground(p.theme.Muted)
	text := lipgloss.NewStyle().Foreground(p.theme.Text)
	marker := lipgloss.NewStyle().Foreground(p.theme.Primary).Bold(true)
	highlight := lipgloss.NewStyle().Foreground(p.theme.TextHighlight).Bold(true)
	match := lipgloss.NewStyle().Background(p.theme.Highlight).Foreground(lipgloss.Color("0"))
	name := ""
	if p.item != nil {
		name = p.item.Name
	}

	var b strings.Builder
	for i, line := range lines {
		n := i + 1
		line = strings.ReplaceAll(line, "\t", strings.Repeat(" ", tabWidth))
		number := fmt.Sprintf("%*d", digits, n)
		if p.HighlightStart > 0 && n >= p.HighlightStart && n <= p.HighlightEnd {
			b.WriteString(marker.Render(number+" ▌") + styleMatches(line, name, p.query, highlight, match))
		} else {
			b.WriteString(gutter.Render(number+"  ") + styleMatches(line, name, p.query, text, match))
		}
		if i < len(lines)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// styleMatches renders line in base, with occurrences of name (as a whole
// word) and query (case-insensitive substring) styled with match on top.
func styleMatches(line, name, query string, base, match lipgloss.Style) string {
	indices := MatchIndices(line, name, query)
	if len(indices) == 0 {
		return base.Render(line)
	}
	return lipgloss.StyleRunes(line, indices, match.Inherit(base).Inline(true), base.Inline(true))
}

// MatchIndices returns the rune indices in line covered by whole-word
// occurrences of name and case-insensitive occurrences of query. The query
// is skipped when it is empty or the same as the name.
func MatchIndices(line, name, query string) []int {
	runes := []rune(line)
	marked := make([]bool, len(runes))
	if name != "" {
		markAll(runes, []rune(name), marked, true)
	}
	if query != "" && !strings.EqualFold(query, name) {
		lower := []rune(strings.ToLower(line))
		if len(lower) == len(runes) {
			markAll(lower, []rune(strings.ToLower(query)), marked, false)
		}
	}
	var indices []int
	for i, m := range marked {
		if m {
			indices = append(indices, i)
		}
	}
	return indices
}

func markAll(text, word []rune, marked []bool, wholeWord bool) {
	if len(word) == 0 {
		return
	}
	for i := 0; i+len(word) <= len(text); i++ {
		if !runesEqual(text[i:i+len(word)], word) {
			continue
		}
		end := i + len(word)
		if wholeWord && ((i > 0 && isWordRune(text[i-1])) || (end < len(text) && isWordRune(text[end]))) {
			continue
		}
		for j := i; j < end; j++ {
			marked[j] = true
		}
	}
}

func runesEqual(a, b []rune) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// isWordRune reports whether r can be part of a command name.
func isWordRune(r rune) bool {
	return r == '_' || r == '-' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// details describes items whose file can't be shown.
func (p Preview) details(a domain.Alias, err error) string {
	label := lipgloss.NewStyle().Foreground(p.theme.Muted)
	rows := [][2]string{}
	if a.Value != "" && a.Value != a.SourceFile {
		rows = append(rows, [2]string{"value", a.Value})
	}
	if a.SourceFile != "" {
		rows = append(rows, [2]string{"path", a.SourceFile})
	}
	reason := err.Error()
	if errors.Is(err, fs.ErrNotExist) {
		reason = "file not found"
	}
	rows = append(rows, [2]string{"preview", reason})
	var b strings.Builder
	for _, r := range rows {
		b.WriteString(label.Render(fmt.Sprintf("%-8s", r[0])) + r[1] + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// errBinary is shown for files that can't be previewed as text.
var errBinary = errors.New("binary file, not shown")

func readTextLines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0 {
		return nil, errBinary
	}
	return strings.Split(strings.TrimRight(string(data), "\n"), "\n"), nil
}
