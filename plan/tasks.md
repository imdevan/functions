# context

this project was originally a bookmark manager. that is being refactored to be a functions manager. 

# definitions

function:
a function is a shell function but for our case will also include shell scripts. 

lib:
  - a file containing potentially multiple functions 
  - stored in .functions/lib
  - not loaded globally
  - check at top of file to prevent multiple loads pre shell session
  - loaded at top of global or script when needed

global:
  - a file containing potentially multiple functions 
  - stored in .functions/global
  - loaded globally

script:
  - a file containing a singular shell script
  - stored in .functions/scripts
  - not loaded globally
  - referenced in .functions/scripts/aliases. which is sourced in .functions/index

lgs: reference to all of the above

barrel:
file that sources other files. 
index. scripts/aliases

# commands

interactive manager
add
remove
open
sync
eject-templates


## Feature 1: fix interactive list view
- [x] 1.1 should show files in functions in ~/.functions
  - [x] 1.1.1 recursively scan `functions_dir` (not only global/lib/scripts); other files typed `function`
  - [x] 1.1.2 follow symlinks (stowed ~/.functions) with loop protection
  - [x] 1.1.3 skip barrel files (index.*, scripts/aliases.*), hidden files, *.zwc, and index_folders matches
  - [x] 1.1.4 interactive view uses configured `functions_dir`; title shows "Functions"
  - [x] 1.1.5 delete removes `function` type files
  - [x] 1.1.6 ignore invalid `# Function:` header names (fall back to filename)
## Feature 2: refactor add
- [x] 2.1 config options
  - [x] 2.1.1 default_interactive = false
  - [x] 2.1.2 default_func_type = script
  - [x] 2.1.3 open_in_editor = true
  - [x] 2.1.4 load functions_dir and the new options from config file; document in config template, example-config.toml, README

- [x] 2.2 cli input update
  - [x] 2.2.1 funcs add name -> create script ~/.functions/scripts/name.zsh -> open in editor
  - [x] 2.2.2 zsh files use .zsh extension
  - [x] 2.2.3 -e / -n flags to force / skip editor; -f to overwrite an existing file (error otherwise)

- [x] 2.3 flags
  types, only one of the following flags allowed
  - [x] 2.3.1 -l lib flag
  - [x] 2.3.2 -g global flag
  - [x] 2.3.3 -s script flag
  - [x] 2.3.4 flags are mutually exclusive

  each type uses it's own template. and is added to it's own folder.
  - [x] 2.3.5 global: source in .functions/index (reuses existing index.* file, no duplicate lines)
  - [x] 2.3.6 script: add alias to .functions/scripts/aliases (alias defaults to script name, -a to override; file is executable)
  - [x] 2.3.7 lib: no additional change. just add to .functions/lib
  - [x] 2.3.8 fix alias file rewrite dropping script aliases that share the script's name

- [x] 2.4 templates

  - [x] 2.4.1 add template for each function type
  - [x] 2.4.2 templates should be embbedded like config /cmd/funcs/templates/config.toml.tmpl
  - [x] 2.4.3 remove old internal/alias templates; manager receives templates via WithTemplates


- [x] 2.5 form fields
  - [x] 2.5.1 Value (name)
  - [x] 2.5.2 Function type. Horizontal select 1
  - [x] 2.5.3 Description (optional)
  - [x] 2.5.4 shown when no name is given, with -i, or default_interactive = true



## Feature 3: Add template files similar to config
- [x] 3.1 use template files for adding a function, lib, or script. (embedded built-ins, see 2.4)
- [x] 3.2 allow user to make and edit their own templates in ~/.config/funcs/templates
  - [x] 3.2.1 `add` uses `<type>.tmpl` from the templates dir when present, built-in otherwise (per type)
  - [x] 3.2.2 user templates are validated on load; errors name the template path
  - [x] 3.2.3 `eject-templates` always copies the built-ins
  - [x] 3.2.4 tests isolated from the real config dir (temp XDG_CONFIG_HOME)



## Feature 4: command eject-templates

eject built in templates to ~/.config/funcs/templates
so that the user may edit them.
- [x] 4.1 `funcs eject-templates` writes script.tmpl, global.tmpl, lib.tmpl to `$XDG_CONFIG_HOME/funcs/templates`
- [x] 4.2 optional type args to eject only some templates (`funcs eject-templates script lib`)
- [x] 4.3 skip existing templates unless `-f/--force`
- [x] 4.4 document command and template fields in README
 
## Feature 5: remove

- [x] 5.1 remove lgs
  - [x] 5.1.1 `funcs remove <name>` (aliases `rm`, `delete`) deletes the global, lib, script, or other function file; plain aliases still removed from their file
  - [x] 5.1.2 confirmation shows type and path; skip with `-f` or `confirm_delete = false`
  - [x] 5.1.3 success message lists the deleted file and barrel changes
- [x] 5.2 update barrel
  - [x] 5.2.1 remove index source lines for the file (resolves `$HOME`, `~`, `$func_path`-style vars, relative paths, symlinked functions dir)
  - [x] 5.2.2 remove aliases in scripts/aliases that point to the file or are named in its `# Alias:` header
  - [x] 5.2.3 interactive list delete uses the same barrel cleanup
  - [x] 5.2.4 `add` index dedupe uses the same source-line matching


## Feature 7: sync
basically the same operation that is run after all other commands as it's own command

- [x] 7.1 `funcs sync` command (`-n/--dry-run` to preview, `-y/--yes` to skip the prompt), reuses the barrel logic from add/remove/edit
- [x] 7.2 update .functions/index file
  - [x] 7.2.1 check that files from global and scripts/aliases are in index (libs left out: "not loaded globally" per definitions)
  - [x] 7.2.2 check for sources of files that have been removed (paths inside the functions dir; globs and `$(...)` skipped)
    - [x] 7.2.2.1 prompt user for removal of file references
- [x] 7.3 validate that all scripts have an alias in scripts/aliases
  - [x] 7.3.1 if a script does not have an alias create one with the script name as the alias name (`# Alias:` header wins; skip with warning if the name is taken)
  - [x] 7.3.2 check for aliases to files that have been removed.
    - [x] 7.3.2.1 prompt user for removal of aliases as same time as prompt for file removal (single multi-select, all preselected)



## Feature 8: open
with arg: open lgs in editor
no arg: open .functions in editor
if possible on save and close: run sync


## Feature 9: funcs default command with name
what is going on here?: 
~ ❯ funcs name

 ╭──────────────────────╮
 │                      │
 │  Bookmark created:  │
 │ name → cd /home/devy │
 │                      │
 ╰──────────────────────╯
funcs should not create a bookmark.

`funcs name` should:
- function / script exists: open function  /script in $editor
- doesn't exit: prompt user: paraphrasing: "function does not exist. create?"

- [x] 9.1 remove bookmark behaviour from the root command
  - [x] 9.1.1 drop `runAddAlias` (`cd <cwd>` bookmark) and `runAddForm`; `-a/--add` now opens the function add form
  - [x] 9.1.2 success box title "Bookmark created:" -> "Function created:"
  - [x] 9.1.3 remove bookmark integration test
- [x] 9.2 `funcs <name>` when it exists (by name or alias): open its file in the editor (plain alias -> alias file)
- [x] 9.3 `funcs <name>` when missing: confirm "'<name>' does not exist. Create it as a <type>?" then run the `add` flow
  - [x] 9.3.1 `-y/--yes` creates without asking
- [x] 9.4 tests (open existing script, open global, create missing with -y) and README
- [x] 9.5 interactive list `a` key still opens the old bookmark form (`cd <cwd>`); switch it to the function add form
  - [x] 9.5.1 `ui.FunctionFormModel`: the huh add function form as an embeddable modal (esc cancels); `RunFunctionForm` shares the same builder
  - [x] 9.5.2 `a` opens it pre-set to `default_func_type`; submit creates the file from its template, reloads the list, and opens it when `open_in_editor` is set
  - [x] 9.5.3 an existing function file asks to overwrite; old `cd <cwd>` bookmark / `pendingBookmark` path removed
  - [x] 9.5.4 interactive list manager loads templates; help label "add function"; README key table
  - [x] 9.5.5 tests: form opens/cancels, creates a function, overwrite confirmation
- [ ] 9.6 if name matches several kinds (e.g. a script and an alias) let the user choose which to open
