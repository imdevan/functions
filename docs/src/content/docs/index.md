---
title: functions (fm)
description: A function manager for your favorite shell
---


A function manager for your favorite shell

## Features

- Manage shell functions (`global`, `lib`, `scripts`) and aliases seamlessly.
- Automatic double-sourcing guard generation for all created functions.
- Execute scripts on-demand with `fm run <script_name>`.
- Search functions and scripts instantly with `fm search <query>`.
- Interactive TUI browser powered by Bubble Tea.

## Commands

```bash
fm                                  # Open interactive function browser (TUI)
fm <name> [-y]                      # Open a function/script/alias in your editor; offer to create it if missing
fm -a                               # Create a function with the interactive add form
fm add [name] [-g|-l|-s]            # Create a script (default), global, or lib function from a template
fm edit [name]                      # Edit a function or script directly in your editor
fm open [name]                      # Open a function, script, or alias file in your editor
fm remove <name> [-f]               # Remove a function, script, or alias and update the barrels (aliases: rm, delete)
fm search [query]                   # Search functions and aliases by name, file name, alias, or description
fm run <script_name> [args...]      # Search for script name and execute it with arguments
fm config                           # View or edit configuration file in your editor
fm config init                      # Generate default configuration file
fm eject-templates [type...] [-f]   # Copy built-in templates (script, global, lib) to ~/.config/funcs/templates
fm sync [-y] [-n]                   # Update index and script aliases to match the functions dir
```

### Opening by name

```bash
fm deploy        # deploy exists: opens its file in your editor
fm newthing      # not found: "'newthing' does not exist. Create it as a script?" then runs `fm add newthing`
fm newthing -y   # create without asking
```

Names match a function's name or its alias. A plain alias (no file of its own) opens the alias file. New functions use `default_func_type` and `open_in_editor`, the same as `fm add`.

### Adding functions

```bash
fm add deploy              # ~/.functions/scripts/deploy.zsh, alias `deploy` in scripts/aliases.zsh, opens editor
fm add greet -g -a hi      # ~/.functions/global/greet.zsh, sourced in ~/.functions/index.zsh
fm add strings -l          # ~/.functions/lib/strings.zsh (load-once guard, no other changes)
fm add                     # no name (or -i / default_interactive): inline form for name, type, description
```

| Flag | Description |
| --- | --- |
| `-s, --script` | Create a script (default, see `default_func_type`) |
| `-g, --global` | Create a global function |
| `-l, --lib` | Create a lib function |
| `-a, --alias` | Alias name (scripts default to the script name; globals get an alias line in the file) |
| `-d, --description` | Description written to the file header |
| `-i, --interactive` | Fill in details with the interactive form |
| `-e, --editor` / `-n, --no-editor` | Force / skip opening the new file (default: `open_in_editor`) |
| `-f, --force` | Overwrite an existing file |

Only one of `-s`, `-g`, `-l` may be passed. Each type is created from its own template: your copy in `~/.config/funcs/templates` if there is one (see below), otherwise the built-in one. The file extension follows `shell` (`.zsh` for zsh, `.sh` for bash/sh). The global index uses an existing `index.*` file if there is one.

### Removing functions

```bash
fm remove deploy     # confirm, then remove (skip the prompt with -f or confirm_delete = false)
fm rm greet -f
```

Removing a function deletes its file and cleans up the barrels:
- source lines that point to the file are removed from the index (`index.*`). Paths written as `$HOME/...`, `~/...`, or `$func_path/...` all match.
- aliases that point to the file, or are named in its `# Alias:` header, are removed from `scripts/aliases.*`.

Plain aliases are removed from the file that defines them.

### Syncing barrels

```bash
fm sync            # apply additions, prompt before removing stale references
fm sync --dry-run  # (-n) show what would change
fm sync -y         # remove stale references without prompting
```

`sync` does the same barrel upkeep as `add`, `remove`, and editing, as a separate command, for when files are changed by hand:
- sources every `global/` file and `scripts/aliases.*` in the index (libs are not loaded globally, so they are left out)
- adds an alias for every script that has none, named by its `# Alias:` header or else the script name (skipped with a warning if the name is taken)
- finds index lines and aliases that point to files in the functions dir that no longer exist, and asks which to remove in one prompt (everything is preselected)

Only paths inside the functions dir are checked. Globs and command substitutions in the index are left alone.

### Ejecting templates

```bash
fm eject-templates               # writes script.tmpl, global.tmpl, lib.tmpl
fm eject-templates script lib    # only the given types
fm eject-templates --force       # overwrite previously ejected templates
```

Templates are written to `$XDG_CONFIG_HOME/funcs/templates` (default `~/.config/funcs/templates`). Existing files are skipped unless `--force` is passed.

`fm add` uses `~/.config/funcs/templates/<type>.tmpl` (`script.tmpl`, `global.tmpl`, `lib.tmpl`) when the file exists, and the built-in template otherwise. You can eject everything or create only the files you want to customize. A template with a syntax error makes `add` fail with an error that names the file. Templates use Go `text/template` with these fields: `.Name`, `.UpperName`, `.Description`, `.AliasName`, `.Type`, `.Shell`, `.Shebang`, `.FileName`, `.FilePath`, `.SourcePath`.

## Architecture & Storage Layout

Default storage directory: `~/.functions`

```
.functions
├── global
│   └── <global_function>.zsh    # Loaded into global shell on startup
├── lib
│   └── <lib_function>.sh        # Library functions sourced by other functions
└── scripts
    ├── aliases.zsh              # Script aliases loaded on startup
    └── <script_function>.sh     # Executable scripts called on demand
```

## Function Types

- **`global`**: Functions loaded into global shell context on shell load.
- **`lib`**: Library functions imported by other functions via `source "$FUNCTIONS_ROOT/lib/<lib_name>.sh"`.
- **`scripts`**: Standalone executable scripts triggered via `fm run <script_name>` or automatically created script aliases in `scripts/aliases.zsh`.

The interactive browser (`fm`) lists every file under `functions_dir`, including subfolders. Files outside `global`, `lib`, and `scripts` show up as `func`. Barrel files (`index.*`, `scripts/aliases.*`), hidden files, and `*.zwc` files are skipped. Symlinks are followed, so a stowed `~/.functions` works.

## Interactive Browser

`fm` (or `fm -i`) opens an inline browser: a search box, type tabs, and the list on the left, and the selected function's source on the right, with line numbers. For aliases, the alias file is shown with the alias's line marked and scrolled into view. Matches of the name and the search term are highlighted. Below 80 columns only the list is shown; `enter` opens the code preview full width.

| Key | Action |
| --- | --- |
| `/` | Search (filters by name, description, and value); `esc` or `↓` returns to the list |
| `tab` / `shift+tab` | Cycle type: all, global, lib, scripts, funcs, aliases |
| `↑`/`↓`, `j`/`k` | Move selection (`ctrl+n`/`ctrl+p` while searching) |
| `J`/`K`, `shift+↑`/`shift+↓`, `ctrl+d`/`ctrl+u` | Scroll the code preview |
| `enter` | Run the selected function, script, or alias (asks for arguments when it takes any) |
| `r` | Run with arguments: always asks for them |
| `o` | Open the code in your editor (at the function's line), then return to the list |
| `a` / `e` / `d` / `D` | Add function (name, type, description; opens it when `open_in_editor` is set), edit, delete (with confirmation), delete without confirmation |
| `esc` | Clear the search, or quit when it is empty |
| `q`, `ctrl+c` | Quit |
| `?` | Show all keys |

### Running from the browser

`enter` exits the browser and runs the selection in a child `$shell -c` with the terminal attached; the command is echoed first (`❯ greet bob`) and its exit status becomes `fm`'s.

- **Functions** in a global/lib/func file: the functions index is sourced (so other globals are available), then the file, then the function is called.
- **Scripts**: executed directly, or through the shell when not executable.
- **Aliases**: the alias value is run with any arguments appended.

Before running, `fm` checks whether the function reads arguments: a reference to `$1`…`$9`, `$@`, `$*`, `$#`, or `$argv` in its body (comments ignored), or a `# Usage:` / `# Args:` comment containing `<` or `[`. If so, a prompt asks for them, with the usage line as a hint. Arguments are passed to the shell as typed, so quoting, globs, and `$VARS` work. Submit it empty to run without arguments, or `esc` to go back.

```sh
# Usage: greet <name> [greeting]
greet() {
  echo "${2:-hello} $1"
}
```

Because it runs in a child shell, a function that changes the current shell (`cd`, `export`) has no effect after it exits.

The browser is capped at 40 lines below the prompt. Set `fullscreen = true` to use the whole terminal instead, and `highlight` to change the match color.

## Configuration

Configuration location: `~/.config/funcs/config.toml`

Run `fm config init` to create a default configuration file, or `fm config` to open it in your `$EDITOR`.

Options for `fm add`:

```toml
default_interactive = false  # always open the interactive add form
default_func_type = "script" # script | global | lib, used when no type flag is passed
open_in_editor = true        # open new functions in your editor
```

See `example-config.toml` for all options.

