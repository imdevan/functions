package ui

import (
	"io"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"

	"github.com/funcs/internal/domain"
	"github.com/funcs/internal/utils"
)

// AliasItem adapts a domain.Alias (function file, script, or alias) to a
// bubbles list item. Def is set when the item is one function defined
// inside a function file; Alias is then that file's entry.
type AliasItem struct {
	Alias domain.Alias
	Def   *domain.Definition
}

// Title is the function or alias name.
func (i AliasItem) Title() string {
	if i.Def != nil {
		return i.Def.Name
	}
	return i.Alias.Name
}

// Description is the type followed by the most useful detail available.
func (i AliasItem) Description() string {
	return TypeLabel(i.Alias.Type) + " " + i.Detail()
}

// FileName is the base name of the defining file.
func (i AliasItem) FileName() string {
	if i.Alias.SourceFile == "" {
		return ""
	}
	return filepath.Base(i.Alias.SourceFile)
}

// Detail is the text shown after the type badge.
func (i AliasItem) Detail() string {
	if i.Def != nil {
		parts := []string{i.FileName()}
		if len(i.Def.Aliases) > 0 {
			parts = append(parts, "alias "+strings.Join(i.Def.Aliases, ", "))
		}
		if i.Def.Description != "" {
			parts = append(parts, firstLine(i.Def.Description))
		}
		return strings.Join(parts, " · ")
	}
	detail := i.Alias.Description
	if detail == "" && i.Alias.Type == domain.TypeAlias {
		detail = i.Alias.Value
	}
	if detail == "" {
		detail = utils.DisplayPath(i.Alias.SourceFile)
	}
	return firstLine(detail)
}

// FilterValue starts with the name, so match positions inside the name line
// up with the rendered title; the file name, aliases, description, and
// value are searched too.
func (i AliasItem) FilterValue() string {
	parts := []string{i.Title(), i.FileName()}
	if i.Def != nil {
		parts = append(parts, strings.Join(i.Def.Aliases, " "), i.Def.Description)
	} else {
		parts = append(parts, i.Alias.AliasName, i.Alias.Description, i.Alias.Value)
	}
	return strings.Join(parts, " ")
}

// PreviewTarget is what the preview shows: the alias itself, or for a
// function inside a file, the file entry pointed at the function's lines.
func (i AliasItem) PreviewTarget() domain.Alias {
	a := i.Alias
	if i.Def != nil {
		a.Name = i.Def.Name
		a.Description = i.Def.Description
		a.AliasName = strings.Join(i.Def.Aliases, ", ")
		a.Line, a.EndLine = i.Def.Line, i.Def.EndLine
	}
	return a
}

// expandItems turns each alias into list items: one per function defined in
// it when define finds any, otherwise one for the alias itself.
func expandItems(items []domain.Alias, define func(domain.Alias) []domain.Definition) []AliasItem {
	out := make([]AliasItem, 0, len(items))
	for _, a := range items {
		var defs []domain.Definition
		if define != nil {
			defs = define(a)
		}
		if len(defs) == 0 {
			out = append(out, AliasItem{Alias: a})
			continue
		}
		for j := range defs {
			out = append(out, AliasItem{Alias: a, Def: &defs[j]})
		}
	}
	return out
}

func firstLine(s string) string {
	if idx := strings.IndexByte(s, '\n'); idx >= 0 {
		return s[:idx]
	}
	return s
}

// TypeLabel is the short badge text for a function type.
func TypeLabel(t domain.FunctionType) string {
	switch t {
	case "", domain.TypeAlias:
		return "alias"
	case domain.TypeScript:
		return "script"
	case domain.TypeFunction:
		return "func"
	}
	return string(t)
}

// typeOrder is the order types appear in the type line.
var typeOrder = []domain.FunctionType{
	domain.TypeGlobal, domain.TypeLib, domain.TypeScript, domain.TypeFunction, domain.TypeAlias,
}

// typeTabLabel is the plural label used in the type line.
func typeTabLabel(t domain.FunctionType) string {
	switch t {
	case "":
		return "all"
	case domain.TypeScript:
		return "scripts"
	case domain.TypeFunction:
		return "funcs"
	case domain.TypeAlias:
		return "aliases"
	}
	return string(t)
}

// normalizeType maps the empty type to alias.
func normalizeType(t domain.FunctionType) domain.FunctionType {
	if t == "" {
		return domain.TypeAlias
	}
	return t
}

// presentTypes returns "" (all) followed by each type that occurs in items,
// in display order.
func presentTypes(items []AliasItem) []domain.FunctionType {
	seen := map[domain.FunctionType]bool{}
	for _, it := range items {
		seen[normalizeType(it.Alias.Type)] = true
	}
	types := []domain.FunctionType{""}
	for _, t := range typeOrder {
		if seen[t] {
			types = append(types, t)
		}
	}
	return types
}

// aliasItems converts items of the given type ("" for all) into list items.
func aliasItems(items []AliasItem, filter domain.FunctionType) []list.Item {
	out := make([]list.Item, 0, len(items))
	for _, it := range items {
		if filter == "" || normalizeType(it.Alias.Type) == filter {
			out = append(out, it)
		}
	}
	return out
}

// BadgeStyle returns the badge style for a function type, colored from the theme.
func BadgeStyle(theme Theme, t domain.FunctionType) lipgloss.Style {
	color := theme.Primary
	switch normalizeType(t) {
	case domain.TypeAlias:
		color = theme.Tags
	case domain.TypeLib:
		color = theme.Flags
	case domain.TypeScript:
		color = theme.Secondary
	case domain.TypeFunction:
		color = theme.Muted
	}
	return lipgloss.NewStyle().Foreground(color).Bold(true)
}

// aliasDelegate wraps the shared default delegate and prefixes each
// description with a colored type badge.
type aliasDelegate struct {
	list.DefaultDelegate
	theme Theme
}

func newAliasDelegate(theme Theme, spacing string) aliasDelegate {
	base, _ := NewListDelegate(theme, ListDelegateOptions{Spacing: spacing}).(list.DefaultDelegate)
	return aliasDelegate{DefaultDelegate: base, theme: theme}
}

// Render styles the badge and detail separately so the badge color is not
// lost inside the delegate's description style, then defers to the default
// delegate for layout, truncation, and filter-match highlighting.
func (d aliasDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	aliasItem, ok := item.(AliasItem)
	if !ok || !d.ShowDescription {
		d.DefaultDelegate.Render(w, m, index, item)
		return
	}
	descStyle := d.Styles.NormalDesc
	if index == m.Index() && m.FilterState() != list.Filtering {
		descStyle = d.Styles.SelectedDesc
	}
	rest := lipgloss.NewStyle().Foreground(descStyle.GetForeground())
	badge := BadgeStyle(d.theme, aliasItem.Alias.Type).Render(TypeLabel(aliasItem.Alias.Type))
	d.DefaultDelegate.Render(w, m, index, styledItem{
		AliasItem:   aliasItem,
		description: badge + rest.Render(" "+aliasItem.Detail()),
	})
}

// styledItem overrides an item's description with pre-styled text.
type styledItem struct {
	AliasItem
	description string
}

func (s styledItem) Description() string { return s.description }
