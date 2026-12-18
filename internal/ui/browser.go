package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/funcs/internal/domain"
)

// BrowserOptions configures the browser.
type BrowserOptions struct {
	Spacing string // list spacing: compact, tight, space
	// MaxHeight caps the inline UI height (default 40 lines). Ignored when
	// Fullscreen is set.
	MaxHeight int
	// Fullscreen sizes the browser to the whole terminal (run the program
	// with tea.WithAltScreen).
	Fullscreen bool
	// ActionKeys are the caller's list-focus actions, shown in the help.
	ActionKeys []key.Binding
	// SelectHelp is the help text for enter (default "select").
	SelectHelp string
	// Definitions lists the functions defined in a function file; each is
	// shown as its own item. Nil shows one item per file.
	Definitions func(domain.Alias) []domain.Definition
}

// browserFocus is where keystrokes go.
type browserFocus int

const (
	// focusList: keys navigate the list and run single-letter actions.
	focusList browserFocus = iota
	// focusSearch: typing edits the search, which filters the list.
	focusSearch
)

type browserKeys struct {
	Select     key.Binding
	Preview    key.Binding
	Back       key.Binding
	ToList     key.Binding
	ToSearch   key.Binding
	SearchNav  key.Binding
	NextType   key.Binding
	PrevType   key.Binding
	ScrollDown key.Binding
	ScrollUp   key.Binding
	HalfDown   key.Binding
	HalfUp     key.Binding
	Help       key.Binding
	Quit       key.Binding
	ForceQuit  key.Binding
}

func newBrowserKeys(selectHelp string) browserKeys {
	if selectHelp == "" {
		selectHelp = "select"
	}
	return browserKeys{
		Select:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", selectHelp)),
		Preview:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "preview")),
		Back:       key.NewBinding(key.WithKeys("esc", "backspace"), key.WithHelp("esc", "back")),
		ToList:     key.NewBinding(key.WithKeys("esc", "down"), key.WithHelp("esc/↓", "browse list")),
		ToSearch:   key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		SearchNav:  key.NewBinding(key.WithKeys("ctrl+n", "ctrl+p"), key.WithHelp("ctrl+n/p", "move selection")),
		NextType:   key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next type")),
		PrevType:   key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "prev type")),
		ScrollDown: key.NewBinding(key.WithKeys("J", "shift+down"), key.WithHelp("J/shift+↓", "scroll preview")),
		ScrollUp:   key.NewBinding(key.WithKeys("K", "shift+up"), key.WithHelp("K/shift+↑", "scroll preview up")),
		HalfDown:   key.NewBinding(key.WithKeys("ctrl+d"), key.WithHelp("ctrl+d", "preview ½ page down")),
		HalfUp:     key.NewBinding(key.WithKeys("ctrl+u"), key.WithHelp("ctrl+u", "preview ½ page up")),
		Help:       key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "more")),
		Quit:       key.NewBinding(key.WithKeys("q", "esc"), key.WithHelp("q", "quit")),
		ForceQuit:  key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),
	}
}

// Browser is a split list/preview view of functions and aliases: a search
// input and type line above the list on the left, the source file with the
// selected definition highlighted on the right, and key help below.
//
// It handles searching, navigation, type cycling, and preview scrolling.
// The caller handles selection, quitting, and its own actions: check
// ListFocused before treating a key as an action, since keys typed in the
// search belong to it.
type Browser struct {
	items      []AliasItem
	define     func(domain.Alias) []domain.Definition
	search     textinput.Model
	list       list.Model
	preview    Preview
	help       help.Model
	keys       browserKeys
	actionKeys []key.Binding
	theme      Theme
	responsive *ResponsiveManager
	layout     SplitLayout
	types      []domain.FunctionType
	typeIndex  int
	focus      browserFocus
	maxHeight  int
	fullscreen bool
	width      int
	height     int
	// previewMode is the narrow-screen preview opened with enter.
	previewMode bool
	status      string
}

// NewBrowser creates a browser over items.
func NewBrowser(items []domain.Alias, theme Theme, opts BrowserOptions) Browser {
	expanded := expandItems(items, opts.Definitions)
	b := Browser{
		items:      expanded,
		define:     opts.Definitions,
		preview:    NewPreview(theme),
		help:       help.New(),
		keys:       newBrowserKeys(opts.SelectHelp),
		actionKeys: opts.ActionKeys,
		theme:      theme,
		responsive: NewResponsiveManager(80),
		layout:     NewSplitLayout(theme),
		types:      presentTypes(expanded),
		maxHeight:  opts.MaxHeight,
		fullscreen: opts.Fullscreen,
	}
	if b.maxHeight <= 0 {
		b.maxHeight = 40
	}

	b.search = textinput.New()
	b.search.Prompt = "❯ "
	b.search.Placeholder = "/ to search"
	b.search.TextStyle = lipgloss.NewStyle().Foreground(theme.Text)
	b.search.PlaceholderStyle = lipgloss.NewStyle().Foreground(theme.Muted)
	b.search.Cursor.Style = lipgloss.NewStyle().Foreground(theme.Secondary)

	// The search input above replaces the list's own title, filter prompt,
	// and status bar; the list only shows matching items.
	b.list = NewListModel(aliasItems(expanded, ""), newAliasDelegate(theme, opts.Spacing), 0, 0, theme)
	b.list.SetShowHelp(false)
	b.list.SetShowTitle(false)
	b.list.SetShowFilter(false)
	b.list.SetShowStatusBar(false)
	b.list.SetFilteringEnabled(true)
	b.list.KeyMap.Filter.SetEnabled(false)

	b.help.Styles.ShortKey = lipgloss.NewStyle().Foreground(theme.Secondary)
	b.help.Styles.FullKey = b.help.Styles.ShortKey
	b.help.Styles.ShortDesc = lipgloss.NewStyle().Foreground(theme.Muted)
	b.help.Styles.FullDesc = b.help.Styles.ShortDesc
	b.help.Styles.ShortSeparator = b.help.Styles.ShortDesc
	b.help.Styles.FullSeparator = b.help.Styles.ShortDesc
	b.help.Styles.Ellipsis = b.help.Styles.ShortDesc

	b.setFocus(focusList)
	b.Resize(80, 24)
	b.syncPreview()
	return b
}

// Init starts the search cursor blinking.
func (b Browser) Init() tea.Cmd { return textinput.Blink }

// Split reports whether the list and preview are shown side by side.
func (b Browser) Split() bool { return ShouldSplit(b.responsive.Breakpoint()) }

// ListFocused reports whether single-letter keys are free for actions
// (the list or the narrow-screen preview has focus, not the search).
func (b Browser) ListFocused() bool { return b.focus == focusList || b.previewMode }

// PreviewMode reports whether the narrow-screen preview is open.
func (b Browser) PreviewMode() bool { return b.previewMode }

// OpenPreview opens the full-width preview on narrow screens.
func (b *Browser) OpenPreview() {
	if !b.Split() && b.Selected() != nil {
		b.previewMode = true
	}
}

// SetStatus sets the line shown above the key help.
func (b *Browser) SetStatus(s string) { b.status = s }

// Selected returns the highlighted item's alias or function file (for a
// function inside a file, the file's entry), or nil.
func (b Browser) Selected() *domain.Alias {
	if item, ok := b.list.SelectedItem().(AliasItem); ok {
		a := item.Alias
		return &a
	}
	return nil
}

// SelectedItem returns the highlighted list item.
func (b Browser) SelectedItem() (AliasItem, bool) {
	item, ok := b.list.SelectedItem().(AliasItem)
	return item, ok
}

// Count is the number of items shown and the total for the active type.
func (b Browser) Count() (visible, total int) {
	return len(b.list.VisibleItems()), len(b.list.Items())
}

// SetItems replaces the items, keeping the type, search, and (when it still
// exists) the selected name. Cached file contents are dropped.
func (b *Browser) SetItems(items []domain.Alias) {
	var selected string
	if item, ok := b.SelectedItem(); ok {
		selected = item.Title()
	}
	active := b.types[b.typeIndex]
	b.items = expandItems(items, b.define)
	b.types = presentTypes(b.items)
	b.typeIndex = 0
	for i, t := range b.types {
		if t == active {
			b.typeIndex = i
		}
	}
	b.list.SetItems(aliasItems(b.items, b.types[b.typeIndex]))
	b.applySearch()
	for i, it := range b.list.VisibleItems() {
		if ai, ok := it.(AliasItem); ok && ai.Title() == selected {
			b.list.Select(i)
			break
		}
	}
	b.preview.Invalidate()
	b.syncPreview()
	if len(b.list.VisibleItems()) == 0 {
		b.previewMode = false
	}
}

// headerHeight is the search line plus the type line above the list.
const headerHeight = 2

// Resize lays out the panes for a terminal of the given size.
func (b *Browser) Resize(width, height int) {
	b.width, b.height = width, height
	b.responsive.SetWidth(width)
	b.help.Width = width

	total := height
	if !b.fullscreen {
		// Inline: leave the last row for the cursor and stay compact.
		total = min(height-1, b.maxHeight)
	}
	total = max(total, 8)
	b.layout.Width = width
	b.layout.Height = max(total-lipgloss.Height(b.footer()), 5)

	var listWidth, h int
	if b.Split() {
		var rw int
		listWidth, rw, h = b.layout.ContentSizes()
		b.preview.SetSize(rw, h)
		b.previewMode = false
	} else {
		listWidth, h = b.layout.SingleContentSize()
		b.preview.SetSize(listWidth, h)
	}
	b.list.SetSize(listWidth, max(h-headerHeight, 1))
	b.search.Width = max(listWidth-lipgloss.Width(b.search.Prompt)-1, 1)
}

// applySearch filters the list with the current search text. Filtering is
// synchronous so the selection and preview update on every keystroke.
func (b *Browser) applySearch() {
	if q := b.search.Value(); strings.TrimSpace(q) != "" {
		b.list.SetFilterText(q)
	} else {
		b.list.ResetFilter()
	}
	b.syncPreview()
}

// syncPreview points the preview at the selected item and passes it the
// current search to highlight.
func (b *Browser) syncPreview() {
	if item, ok := b.SelectedItem(); ok {
		target := item.PreviewTarget()
		b.preview.SetItem(&target)
	} else {
		b.preview.SetItem(nil)
	}
	b.preview.SetQuery(b.search.Value())
}

func (b *Browser) setFocus(f browserFocus) {
	b.focus = f
	if f == focusSearch {
		b.search.Focus()
		b.search.PromptStyle = lipgloss.NewStyle().Foreground(b.theme.Secondary)
	} else {
		b.search.Blur()
		b.search.PromptStyle = lipgloss.NewStyle().Foreground(b.theme.Muted)
	}
}

// Update handles navigation, search, type cycling, and preview scrolling.
func (b Browser) Update(msg tea.Msg) (Browser, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		b.Resize(msg.Width, msg.Height)
		return b, nil
	case tea.KeyMsg:
		b.status = ""
		if key.Matches(msg, b.keys.NextType, b.keys.PrevType) {
			delta := 1
			if key.Matches(msg, b.keys.PrevType) {
				delta = -1
			}
			b.cycleType(delta)
			return b, nil
		}
		switch msg.String() {
		case "shift+down":
			b.preview.ScrollDown(1)
			return b, nil
		case "shift+up":
			b.preview.ScrollDown(-1)
			return b, nil
		}
		if b.previewMode {
			return b.updatePreviewMode(msg)
		}
		if b.focus == focusSearch {
			return b.updateSearch(msg)
		}
		return b.updateList(msg)
	}

	// Cursor blink and other non-key messages.
	var cmds []tea.Cmd
	var cmd tea.Cmd
	b.search, cmd = b.search.Update(msg)
	cmds = append(cmds, cmd)
	b.list, cmd = b.list.Update(msg)
	cmds = append(cmds, cmd)
	return b, tea.Batch(cmds...)
}

// updateSearch handles keys while the search input has focus: everything
// typed edits the search; esc or ↓ moves focus to the list.
func (b Browser) updateSearch(msg tea.KeyMsg) (Browser, tea.Cmd) {
	switch {
	case key.Matches(msg, b.keys.ToList):
		b.setFocus(focusList)
		return b, nil
	case msg.String() == "ctrl+n":
		b.list.CursorDown()
		b.syncPreview()
		return b, nil
	case msg.String() == "ctrl+p":
		b.list.CursorUp()
		b.syncPreview()
		return b, nil
	case msg.String() == "up":
		return b, nil
	}
	before := b.search.Value()
	var cmd tea.Cmd
	b.search, cmd = b.search.Update(msg)
	if b.search.Value() != before {
		b.applySearch()
	}
	return b, cmd
}

// updateList handles keys while the list has focus: navigation and preview
// scrolling; / (or ↑ past the first item) goes to the search.
func (b Browser) updateList(msg tea.KeyMsg) (Browser, tea.Cmd) {
	switch {
	case key.Matches(msg, b.keys.ToSearch):
		b.setFocus(focusSearch)
		return b, textinput.Blink
	case key.Matches(msg, b.list.KeyMap.CursorUp) && b.list.Index() == 0:
		b.setFocus(focusSearch)
		return b, textinput.Blink
	case key.Matches(msg, b.keys.Help):
		b.help.ShowAll = !b.help.ShowAll
		b.Resize(b.width, b.height)
		return b, nil
	case key.Matches(msg, b.keys.ScrollDown):
		b.preview.ScrollDown(1)
		return b, nil
	case key.Matches(msg, b.keys.ScrollUp):
		b.preview.ScrollDown(-1)
		return b, nil
	case key.Matches(msg, b.keys.HalfDown):
		b.preview.ScrollDown(b.preview.HalfPage())
		return b, nil
	case key.Matches(msg, b.keys.HalfUp):
		b.preview.ScrollDown(-b.preview.HalfPage())
		return b, nil
	}
	// Navigation (↑/↓, j/k, pgup/pgdn, g/G) is handled by the list. Keys
	// that would change the list's own filter state are not forwarded.
	if key.Matches(msg, b.list.KeyMap.ClearFilter, b.list.KeyMap.Quit, b.list.KeyMap.ShowFullHelp, b.list.KeyMap.CloseFullHelp) {
		return b, nil
	}
	var cmd tea.Cmd
	b.list, cmd = b.list.Update(msg)
	b.syncPreview()
	return b, cmd
}

// updatePreviewMode handles keys in the narrow-screen preview.
func (b Browser) updatePreviewMode(msg tea.KeyMsg) (Browser, tea.Cmd) {
	switch {
	case key.Matches(msg, b.keys.Back):
		b.previewMode = false
		return b, nil
	case key.Matches(msg, b.keys.Help):
		b.help.ShowAll = !b.help.ShowAll
		b.Resize(b.width, b.height)
		return b, nil
	}
	var cmd tea.Cmd
	b.preview, cmd = b.preview.Update(msg)
	return b, cmd
}

// ClearSearch empties the search and returns true if it had text.
func (b *Browser) ClearSearch() bool {
	if b.search.Value() == "" {
		return false
	}
	b.search.SetValue("")
	b.applySearch()
	return true
}

func (b *Browser) cycleType(delta int) {
	n := len(b.types)
	b.typeIndex = ((b.typeIndex+delta)%n + n) % n
	b.list.SetItems(aliasItems(b.items, b.types[b.typeIndex]))
	b.list.ResetSelected()
	b.applySearch()
}

// shortHelpKeys returns the bindings for the one-line help, trimmed by
// breakpoint so narrow terminals show only the essentials.
func (b Browser) shortHelpKeys() []key.Binding {
	enter := b.keys.Select
	if !b.Split() && !b.previewMode {
		enter = b.keys.Preview
	}
	var all []key.Binding
	switch {
	case b.previewMode:
		all = append([]key.Binding{enter, b.keys.Back}, b.actionKeys...)
		all = append(all, b.keys.Quit, b.keys.Help)
	case b.focus == focusSearch:
		all = []key.Binding{enter, b.keys.ToList, b.keys.NextType, b.keys.SearchNav, b.keys.ForceQuit}
	default:
		all = append([]key.Binding{enter, b.keys.ToSearch, b.keys.NextType}, b.actionKeys...)
		all = append(all, b.keys.Quit, b.keys.Help)
	}
	var keep int
	switch b.responsive.Breakpoint() {
	case BreakpointXS:
		keep = 2
	case BreakpointSM:
		keep = 3
	case BreakpointMD:
		keep = 4
	default:
		keep = len(all)
	}
	return all[:min(keep, len(all))]
}

func (b Browser) fullHelpKeys() [][]key.Binding {
	return [][]key.Binding{
		{b.keys.ToSearch, b.keys.ToList, b.list.KeyMap.CursorUp, b.list.KeyMap.CursorDown, b.keys.SearchNav, b.keys.NextType, b.keys.PrevType},
		append([]key.Binding{b.keys.Select}, b.actionKeys...),
		{b.keys.ScrollDown, b.keys.ScrollUp, b.keys.HalfDown, b.keys.HalfUp, b.keys.Quit},
	}
}

// typeLine renders "all global lib scripts aliases" with the active type
// emphasized, plus the match count on the right.
func (b Browser) typeLine(width int) string {
	muted := lipgloss.NewStyle().Foreground(b.theme.Muted)
	active := lipgloss.NewStyle().Foreground(b.theme.Primary).Bold(true)
	var parts []string
	for i, t := range b.types {
		if i == b.typeIndex {
			parts = append(parts, active.Render(typeTabLabel(t)))
		} else {
			parts = append(parts, muted.Render(typeTabLabel(t)))
		}
	}
	left := "  " + strings.Join(parts, "  ")
	visible, total := b.Count()
	count := muted.Render(fmt.Sprintf("%d/%d", visible, total))
	gap := width - lipgloss.Width(left) - lipgloss.Width(count)
	if gap < 1 {
		return lipgloss.NewStyle().MaxWidth(width).Render(left)
	}
	return left + strings.Repeat(" ", gap) + count
}

func (b Browser) listPane() string {
	return b.search.View() + "\n" + b.typeLine(b.list.Width()) + "\n" + b.list.View()
}

func (b Browser) footer() string {
	status := lipgloss.NewStyle().Foreground(b.theme.Secondary).Render(b.status)
	var helpView string
	if b.help.ShowAll {
		helpView = b.help.FullHelpView(b.fullHelpKeys())
	} else {
		helpView = b.help.ShortHelpView(b.shortHelpKeys())
	}
	return status + "\n" + lipgloss.NewStyle().PaddingLeft(1).Render(helpView)
}

// View renders the panes and the footer.
func (b Browser) View() string {
	var body string
	switch {
	case b.Split():
		body = b.layout.Render(b.listPane(), b.preview.View())
	case b.previewMode:
		body = b.layout.RenderSingle(b.preview.View())
	default:
		body = b.layout.RenderSingle(b.listPane())
	}
	return body + "\n" + b.footer()
}
