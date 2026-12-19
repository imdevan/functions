package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime/debug"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"

	"github.com/funcs/internal/adapters/editor"
	"github.com/funcs/internal/adapters/tty"
	"github.com/funcs/internal/alias"
	"github.com/funcs/internal/config"
	"github.com/funcs/internal/domain"
	"github.com/funcs/internal/flags"
	pkg "github.com/funcs/internal/package"
	"github.com/funcs/internal/ui"
)

// Metadata loaded from package.toml at build time
var (
	version = pkg.Version()
	name    = pkg.Name()
	short   = pkg.Short()
)

type rootOptions struct {
	configPath  string
	showVersion bool
	interactive bool
	add         bool
	yes         bool
}

var rootCmd = newRootCmd()

// Execute is the CLI entrypoint.
func Execute() error {
	return rootCmd.Execute()
}

func newRootCmd() *cobra.Command {
	opts := &rootOptions{}
	cmd := &cobra.Command{
		Use:     name + " [name]",
		Aliases: []string{"fm"},
		Short:   short,
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.showVersion {
				ver := resolvedVersion()
				cmd.Printf("%s\n", ver)
				return nil
			}

			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("failed to get working directory: %w", err)
			}

			cfg := config.Load(cwd, opts.configPath)

			// Interactive mode: if explicit -i flag, or if no args/commands are provided
			isNoArgsOrCommands := len(args) == 0 && !opts.add

			if opts.interactive || isNoArgsOrCommands {
				return runInteractive(cmd, opts, cfg)
			}

			cmd.SilenceUsage = true

			// Interactive add form
			if opts.add {
				return runAdd(cmd, args, &addOptions{configPath: opts.configPath, interactive: true})
			}

			// funcs <name>: open it, or offer to create it
			return runOpenOrCreate(cmd, args[0], opts, cfg)
		},
	}

	flags.SetPersistent(cmd, &opts.configPath, "config", "c", "config file path")

	flags.Set(cmd, &opts.interactive, "interactive", "i", "interactive alias/function browser")
	flags.Set(cmd, &opts.add, "add", "a", "interactive add function form")
	flags.Set(cmd, &opts.yes, "yes", "y", "create a missing function without asking")

	flags.Set(cmd, &opts.showVersion, "version", "v", "print version information")

	cmd.AddCommand(newAddCmd())
	cmd.AddCommand(newRemoveCmd())
	cmd.AddCommand(newEditCmd())
	cmd.AddCommand(newOpenCmd())
	cmd.AddCommand(newSearchCmd())
	cmd.AddCommand(newRunCmd())
	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newImportCmd())
	cmd.AddCommand(newConfigCmd())
	cmd.AddCommand(newEjectTemplatesCmd())
	cmd.AddCommand(newSyncCmd())
	cmd.AddCommand(newCompletionCmd())

	return cmd
}

func resolvedVersion() string {
	ver := version
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ver
	}
	if ver == "dev" && strings.TrimSpace(info.Main.Version) != "" && info.Main.Version != "(devel)" {
		ver = info.Main.Version
	}
	return ver
}

func printSuccess(cfg domain.Config, action, aliasName, value string) {
	theme := ui.ThemeFromConfig(cfg)
	inline := action == "deleted"
	var body string
	if value != "" {
		body = fmt.Sprintf("%s → %s", aliasName, value)
	} else {
		body = aliasName
	}
	fmt.Println(ui.SuccessMessage(theme, action, body, inline))
}

func openEditor(editorName, filePath string, line int) error {
	if editorName == "" {
		return fmt.Errorf("no editor configured")
	}

	editorAdapter := editor.New(editorName)
	if line > 0 {
		return editorAdapter.OpenAtLine(filePath, line)
	}
	return editorAdapter.Open(filePath)
}

func runAliasFormWorkflow(
	cmd *cobra.Command,
	cfg domain.Config,
	aliasManager *alias.Manager,
	m ui.AliasFormModel,
	initialAlias domain.Alias,
	exists bool,
	isEdit bool,
	cancelAction string,
) error {
	progOpts := tty.GetProgramOptions(tea.WithoutSignalHandler())
	p := tea.NewProgram(m, progOpts...)
	result, err := p.Run()
	if err != nil {
		return err
	}

	fm, ok := result.(ui.AliasFormModel)
	if !ok || !fm.IsCompleted() {
		theme := ui.ThemeFromConfig(cfg)
		cmd.Println(ui.CanceledMessage(theme, cancelAction))
		return nil
	}

	fName, fValue, fDesc := fm.Values()

	// Existing function files are edited in place (rename/description) so
	// their contents and barrel entries are kept.
	if exists && isEdit && initialAlias.Type.IsFile() {
		updated, err := aliasManager.UpdateFunction(initialAlias.Name, fName, fDesc)
		if err != nil {
			return err
		}
		printSuccess(cfg, "updated", updated.Name, updated.SourceFile)
		return nil
	}

	// If the name changed and we are editing an existing alias, delete the old one
	if exists && isEdit && fName != initialAlias.Name {
		if err := aliasManager.Delete(initialAlias.Name); err != nil {
			return err
		}
	}

	alreadyExists, err := aliasManager.Exists(fName)
	if err != nil {
		return err
	}

	newAl := domain.Alias{
		Name:        fName,
		Value:       fValue,
		Description: fDesc,
		SourceFile:  initialAlias.SourceFile,
		Type:        initialAlias.Type,
		AliasName:   initialAlias.AliasName,
	}

	if err := aliasManager.Add(newAl); err != nil {
		return err
	}

	action := "created"
	if alreadyExists {
		action = "updated"
	}
	printSuccess(cfg, action, fName, fValue)
	return nil
}

func runInteractive(cmd *cobra.Command, opts *rootOptions, cfg domain.Config) error {
	// Templates are loaded so the list's add form can create functions.
	aliasManager, err := newFunctionManager(cfg)
	if err != nil {
		return err
	}
	aliases, err := aliasManager.Load()
	if err != nil {
		return err
	}

	if len(aliases) == 0 {
		cmd.Printf("No functions found in %s. Add one with: %s add [name]\n", aliasManager.FunctionsDir(), name)
		return nil
	}

	return runAliasListing(aliases, cfg, aliasManager)
}

func sortAliases(aliases []domain.Alias, sortBy string) {
	switch sortBy {
	case "a-z", "A to Z":
		for i := 0; i < len(aliases)-1; i++ {
			for j := i + 1; j < len(aliases); j++ {
				if strings.ToLower(aliases[i].Name) > strings.ToLower(aliases[j].Name) {
					aliases[i], aliases[j] = aliases[j], aliases[i]
				}
			}
		}
	case "z-a", "Z to A":
		for i := 0; i < len(aliases)-1; i++ {
			for j := i + 1; j < len(aliases); j++ {
				if strings.ToLower(aliases[i].Name) < strings.ToLower(aliases[j].Name) {
					aliases[i], aliases[j] = aliases[j], aliases[i]
				}
			}
		}
	default:
		// Default is "newest" / natural order (no-op)
	}
}

func runAliasListing(aliases []domain.Alias, cfg domain.Config, aliasManager *alias.Manager) error {
	sortAliases(aliases, cfg.DefaultSortBy)

	theme := ui.ThemeFromConfig(cfg)
	model := aliasListModel{
		browser: ui.NewBrowser(aliases, theme, ui.BrowserOptions{
			Spacing:     cfg.ListSpacing,
			Fullscreen:  cfg.Fullscreen,
			SelectHelp:  "run",
			Definitions: aliasManager.Definitions,
			ActionKeys:  []key.Binding{listKeys.Open, listKeys.RunArgs, listKeys.Add, listKeys.Edit, listKeys.Delete, listKeys.ForceDelete},
		}),
		theme:   theme,
		manager: aliasManager,
		config:  cfg,
	}

	opts := tty.GetProgramOptions(tea.WithoutSignalHandler())
	if cfg.Fullscreen {
		opts = append(opts, tea.WithAltScreen())
	}

	final, err := tea.NewProgram(model, opts...).Run()
	if err != nil {
		return fmt.Errorf("failed to run interactive list: %w", err)
	}
	fm, ok := final.(aliasListModel)
	if !ok {
		return nil
	}
	if fm.output != "" {
		fmt.Println(fm.output)
	}
	if fm.run != nil {
		return runTarget(cfg, aliasManager, *fm.run)
	}
	return nil
}

// runRequest is a function the user chose to run from the list; it runs
// after the UI exits so it gets the terminal.
type runRequest struct {
	target alias.RunTarget
	args   string
}

// runTarget runs the chosen function in a child shell with the terminal
// attached. A non-zero exit status is passed on as the process's own.
func runTarget(cfg domain.Config, aliasManager *alias.Manager, req runRequest) error {
	theme := ui.ThemeFromConfig(cfg)
	line := alias.CommandLine(req.target, req.args)
	fmt.Fprintln(os.Stderr, lipgloss.NewStyle().Foreground(theme.Muted).Render("❯ "+line))

	c := aliasManager.RunCmd(req.target, req.args)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := c.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		os.Exit(exitErr.ExitCode())
	}
	if err != nil {
		return fmt.Errorf("failed to run %s: %w", line, err)
	}
	return nil
}

// listKeys are the interactive list's own actions; the browser handles
// search, navigation, and preview scrolling.
var listKeys = struct {
	Open, RunArgs, Add, Edit, Delete, ForceDelete key.Binding
}{
	Open:        key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "open in editor")),
	RunArgs:     key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "run with args")),
	Add:         key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add function")),
	Edit:        key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
	Delete:      key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
	ForceDelete: key.NewBinding(key.WithKeys("D"), key.WithHelp("D", "force delete")),
}

type aliasListModel struct {
	browser       ui.Browser
	theme         ui.Theme
	manager       *alias.Manager
	config        domain.Config
	confirmMode   bool
	confirmModel  *ui.ConfirmationModel
	addMode       bool
	addModel      *ui.FunctionFormModel
	editMode      bool
	editModel     *ui.AliasFormModel
	editingAlias  string
	pendingAction string
	pendingItem   domain.Alias
	pendingAdd    *ui.FunctionFormValues
	argsMode      bool
	argsModel     *ui.ArgsPromptModel
	argsTarget    alias.RunTarget
	screenW       int
	screenH       int
	// output is printed after the UI exits (the selected value).
	output string
	// run is the function to run after the UI exits.
	run      *runRequest
	quitting bool
}

// editorClosedMsg is sent when the editor opened with o exits.
type editorClosedMsg struct {
	name string
	err  error
}

func (m aliasListModel) Init() tea.Cmd {
	return m.browser.Init()
}

// sizeForm passes the modal size to a form.
func (m aliasListModel) sizeForm(form *ui.AliasFormModel) *ui.AliasFormModel {
	if m.screenW == 0 {
		return form
	}
	mw, mh := modalDimensions(m.screenW, m.screenH)
	updated, _ := form.Update(tea.WindowSizeMsg{Width: mw, Height: mh})
	if fm, ok := updated.(ui.AliasFormModel); ok {
		return &fm
	}
	return form
}

func (m aliasListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.screenW, m.screenH = size.Width, size.Height
		m.browser.Resize(size.Width, size.Height)
		if m.addModel != nil {
			updated, _ := m.addModel.Update(size)
			m.addModel = &updated
		}
		if m.editModel != nil {
			m.editModel = m.sizeForm(m.editModel)
		}
		if m.argsModel != nil {
			updated, _ := m.argsModel.Update(size)
			m.argsModel = &updated
		}
		return m, nil
	}

	if done, ok := msg.(editorClosedMsg); ok {
		// The file may have been renamed, emptied, or gained functions.
		m.reloadList()
		if done.err != nil {
			m.browser.SetStatus(fmt.Sprintf("✗ Editor failed: %s", done.err))
		} else {
			m.browser.SetStatus(fmt.Sprintf("✓ Closed %s", done.name))
		}
		return m, nil
	}

	switch {
	case m.argsMode && m.argsModel != nil:
		return m.updateArgs(msg)
	case m.editMode && m.editModel != nil:
		return m.updateEdit(msg)
	case m.addMode && m.addModel != nil:
		return m.updateAdd(msg)
	case m.confirmMode && m.confirmModel != nil:
		return m.updateConfirm(msg)
	}

	if msg, ok := msg.(tea.KeyMsg); ok {
		if model, cmd, handled := m.handleKey(msg); handled {
			return model, cmd
		}
	}

	var cmd tea.Cmd
	m.browser, cmd = m.browser.Update(msg)
	return m, cmd
}

// handleKey runs the list's own keys: quitting, selecting, and the
// single-letter actions (only while the search does not have focus).
func (m aliasListModel) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd, bool) {
	switch msg.String() {
	case "ctrl+c":
		return m.quit("")
	case "enter":
		item, ok := m.browser.SelectedItem()
		if !ok {
			return m, nil, true
		}
		if !m.browser.Split() && !m.browser.PreviewMode() {
			m.browser.OpenPreview()
			return m, nil, true
		}
		return m.startRun(item, false)
	}
	if !m.browser.ListFocused() {
		return m, nil, false
	}

	switch msg.String() {
	case "q":
		return m.quit("")
	case "esc":
		if m.browser.PreviewMode() {
			return m, nil, false
		}
		if m.browser.ClearSearch() {
			return m, nil, true
		}
		return m.quit("")
	case "o":
		item, ok := m.browser.SelectedItem()
		if !ok {
			return m, nil, true
		}
		return m, m.openInEditor(item), true
	case "r":
		item, ok := m.browser.SelectedItem()
		if !ok {
			return m, nil, true
		}
		return m.startRun(item, true)
	case "a":
		fnType, err := domain.ParseFunctionType(m.config.DefaultFuncType)
		if err != nil {
			fnType = domain.TypeScript
		}
		form := ui.NewFunctionFormModel(m.theme, ui.FunctionFormValues{Type: fnType})
		if m.screenW > 0 {
			form, _ = form.Update(tea.WindowSizeMsg{Width: m.screenW, Height: m.screenH})
		}
		m.addModel = &form
		m.addMode = true
		return m, form.Init(), true
	case "e":
		item := m.browser.Selected()
		if item == nil {
			return m, nil, true
		}
		formModel := ui.NewAliasFormModelEdit(m.theme, *item)
		m.editModel = m.sizeForm(&formModel)
		m.editMode = true
		m.editingAlias = item.Name
		return m, formModel.Init(), true
	case "d", "D":
		item, ok := m.browser.SelectedItem()
		if !ok {
			return m, nil, true
		}
		// Deleting a function inside a file removes the whole file, so it
		// is always confirmed, even with D or confirm_delete = false.
		inFile := item.Def != nil
		if !inFile && (msg.String() == "D" || !m.config.ConfirmDelete) {
			m.deleteItem(item.Alias.Name)
			return m, nil, true
		}
		prompt := fmt.Sprintf("Delete %s '%s'?", ui.TypeLabel(item.Alias.Type), item.Alias.Name)
		if inFile {
			prompt = fmt.Sprintf("'%s' is defined in %s. Delete the whole file?", item.Def.Name, item.FileName())
		}
		m.pendingAction = "Delete"
		m.pendingItem = item.Alias
		confirmModel := ui.NewConfirmationModel("Delete", prompt, m.theme).WithTitleColor(m.theme.Error)
		m.confirmModel = &confirmModel
		m.confirmMode = true
		return m, confirmModel.Init(), true
	}
	return m, nil, false
}

// startRun runs item once the UI exits, first asking for arguments when it
// reads them (or always, with forcePrompt).
func (m aliasListModel) startRun(item ui.AliasItem, forcePrompt bool) (tea.Model, tea.Cmd, bool) {
	target := alias.RunTarget{Alias: item.Alias, Def: item.Def}
	needsArgs, usage := alias.ArgsInfo(target)
	if !needsArgs && !forcePrompt {
		m.run = &runRequest{target: target}
		return m.quit("")
	}
	prompt := ui.NewArgsPromptModel(m.theme, target.Name(), usage)
	if m.screenW > 0 {
		prompt, _ = prompt.Update(tea.WindowSizeMsg{Width: m.screenW, Height: m.screenH})
	}
	m.argsModel = &prompt
	m.argsMode = true
	m.argsTarget = target
	return m, prompt.Init(), true
}

func (m aliasListModel) updateArgs(msg tea.Msg) (tea.Model, tea.Cmd) {
	updated, cmd := m.argsModel.Update(msg)
	m.argsModel = &updated
	switch {
	case updated.IsCancelled():
		m.argsMode = false
		m.argsModel = nil
		return m, nil
	case updated.IsCompleted():
		m.argsMode = false
		m.argsModel = nil
		m.run = &runRequest{target: m.argsTarget, args: updated.Args()}
		model, quitCmd, _ := m.quit("")
		return model, quitCmd
	}
	return m, cmd
}

// openInEditor suspends the UI and opens item's file in the editor, at the
// function's line for a function inside a file.
func (m aliasListModel) openInEditor(item ui.AliasItem) tea.Cmd {
	path := item.Alias.SourceFile
	if path == "" {
		path = m.manager.IndexFile()
	}
	line := item.Alias.Line
	if item.Def != nil {
		line = item.Def.Line
	}
	return m.openPath(item.Title(), path, line)
}

// openPath suspends the UI and opens path in the editor at line (0 for the
// top); name labels the status shown when the editor closes.
func (m aliasListModel) openPath(name, path string, line int) tea.Cmd {
	editorCmd, err := editor.New(m.config.Editor).Cmd(path, line)
	if err != nil {
		return func() tea.Msg { return editorClosedMsg{name: name, err: err} }
	}
	return tea.ExecProcess(editorCmd, func(err error) tea.Msg {
		return editorClosedMsg{name: name, err: err}
	})
}

func (m aliasListModel) quit(output string) (tea.Model, tea.Cmd, bool) {
	m.output = output
	m.quitting = true
	return m, tea.Quit, true
}

func (m *aliasListModel) deleteItem(name string) {
	if err := m.manager.Delete(name); err != nil {
		m.browser.SetStatus(fmt.Sprintf("✗ Failed to delete: %s", err))
		return
	}
	m.reloadList()
	m.browser.SetStatus(fmt.Sprintf("✓ Deleted %s", name))
}

func (m aliasListModel) updateEdit(msg tea.Msg) (tea.Model, tea.Cmd) {
	updatedModel, cmd := m.editModel.Update(msg)
	if updatedForm, ok := updatedModel.(ui.AliasFormModel); ok {
		m.editModel = &updatedForm
	}

	if m.editModel.IsCancelled() {
		m.editMode = false
		m.editModel = nil
		return m, nil
	}
	if !m.editModel.IsCompleted() {
		return m, cmd
	}

	m.editMode = false
	nameInput, valueInput, descInput := m.editModel.Values()
	m.editModel = nil

	oldAl, loadErr := m.manager.Get(m.editingAlias)

	// Function files are renamed/updated in place, keeping their contents.
	if loadErr == nil && oldAl.Type.IsFile() {
		if _, err := m.manager.UpdateFunction(oldAl.Name, nameInput, descInput); err != nil {
			m.browser.SetStatus(fmt.Sprintf("✗ Failed to update: %s", err))
		} else {
			m.reloadList()
		}
		return m, nil
	}

	// If the name changed, delete the old one
	if m.editingAlias != nameInput {
		if err := m.manager.Delete(m.editingAlias); err != nil {
			m.browser.SetStatus(fmt.Sprintf("✗ Failed to delete old alias: %s", err))
			return m, nil
		}
	}

	al := domain.Alias{
		Name:        nameInput,
		Value:       valueInput,
		Description: descInput,
	}
	if loadErr == nil {
		al.SourceFile = oldAl.SourceFile
	}

	if err := m.manager.Add(al); err != nil {
		m.browser.SetStatus(fmt.Sprintf("✗ Failed to update: %s", err))
	} else {
		m.reloadList()
	}
	return m, nil
}

func (m aliasListModel) updateAdd(msg tea.Msg) (tea.Model, tea.Cmd) {
	updated, cmd := m.addModel.Update(msg)
	m.addModel = &updated

	if updated.IsCancelled() {
		m.addMode = false
		m.addModel = nil
		return m, nil
	}
	if !updated.IsCompleted() {
		return m, cmd
	}

	m.addMode = false
	m.addModel = nil
	values := updated.Values()

	// Confirm before replacing an existing function file.
	target := m.manager.FunctionPath(values.Type, values.Name)
	if _, err := os.Stat(target); err == nil {
		m.pendingAction = "Overwrite"
		m.pendingAdd = &values
		confirmModel := ui.NewConfirmationModel(
			"Overwrite Function",
			fmt.Sprintf("%s '%s' exists at %s. Overwrite?", values.Type.Label(), values.Name, target),
			m.theme,
		)
		m.confirmModel = &confirmModel
		m.confirmMode = true
		return m, confirmModel.Init()
	}

	return m, m.createFunction(values)
}

// createFunction writes a new function file from its type's template,
// reloads the list, and opens the file when open_in_editor is set.
func (m *aliasListModel) createFunction(values ui.FunctionFormValues) tea.Cmd {
	if err := m.manager.Add(domain.Alias{
		Name:        values.Name,
		Type:        values.Type,
		Description: values.Description,
	}); err != nil {
		m.browser.SetStatus(fmt.Sprintf("✗ Failed to add: %s", err))
		return nil
	}
	m.reloadList()
	m.browser.SetStatus(fmt.Sprintf("✓ Created [%s] %s", values.Type.Label(), values.Name))
	if m.config.OpenInEditor {
		return m.openPath(values.Name, m.manager.FunctionPath(values.Type, values.Name), 0)
	}
	return nil
}

func (m aliasListModel) updateConfirm(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	updated, cmd := m.confirmModel.Update(keyMsg)
	updatedConfirm, ok := updated.(ui.ConfirmationModel)
	if !ok {
		return m, cmd
	}
	m.confirmModel = &updatedConfirm
	if cmd == nil {
		return m, nil
	}
	if _, isQuit := cmd().(tea.QuitMsg); !isQuit {
		return m, cmd
	}

	m.confirmMode = false
	if m.confirmModel.ChoiceValue() {
		return m.executeAction()
	}
	if m.pendingAction != "Delete" {
		m.browser.SetStatus(fmt.Sprintf("%s cancelled", m.pendingAction))
	}
	m.pendingAction = ""
	return m, nil
}

func (m aliasListModel) View() string {
	if m.quitting {
		// Clear the inline UI so only the printed result remains.
		return ""
	}
	view := m.browser.View()
	var modal string
	switch {
	case m.argsMode && m.argsModel != nil:
		modal = m.argsModel.View()
	case m.addMode && m.addModel != nil:
		modal = m.addModel.View()
	case m.editMode && m.editModel != nil:
		modal = m.editModel.View()
	case m.confirmMode && m.confirmModel != nil:
		modal = m.confirmModel.View()
	default:
		return view
	}
	return ui.Center(view, modal, m.screenW, lipgloss.Height(view))
}

func (m *aliasListModel) reloadList() {
	aliases, err := m.manager.Load()
	if err != nil {
		m.browser.SetStatus(fmt.Sprintf("✗ Failed to reload: %s", err))
		return
	}
	sortAliases(aliases, m.config.DefaultSortBy)
	m.browser.SetItems(aliases)
}

func modalDimensions(screenW, screenH int) (width, height int) {
	const minW, minH = 80, 20
	width = screenW * 75 / 100
	if width < minW {
		width = minW
	}
	height = screenH * 80 / 100
	if height < minH {
		height = minH
	}
	return
}

func (m aliasListModel) executeAction() (tea.Model, tea.Cmd) {
	switch m.pendingAction {
	case "Delete":
		m.deleteItem(m.pendingItem.Name)
	case "Overwrite":
		if m.pendingAdd != nil {
			values := *m.pendingAdd
			m.pendingAdd = nil
			m.pendingAction = ""
			return m, m.createFunction(values)
		}
	}
	m.pendingAction = ""
	return m, nil
}
