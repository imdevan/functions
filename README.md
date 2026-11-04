# functions (fm)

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
fm add [name] [-g|-l|-s]            # Create a script (default), global, or lib function from a template
fm edit [name]                      # Edit a function or script directly in your editor
fm open [name]                      # Open a function, script, or alias file in your editor
fm delete <name>                    # Delete a function or script
fm search [query]                   # Search functions and aliases by name/description
fm run <script_name> [args...]      # Search for script name and execute it with arguments
fm config                           # View or edit configuration file in your editor
fm config init                      # Generate default configuration file
fm eject-templates [type...] [-f]   # Copy built-in templates (script, global, lib) to ~/.config/funcs/templates
```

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

Only one of `-s`, `-g`, `-l` may be passed. Each type is created from its own built-in template (`cmd/funcs/templates/{script,global,lib}.tmpl`). The file extension follows `shell` (`.zsh` for zsh, `.sh` for bash/sh). The global index uses an existing `index.*` file if there is one.

### Ejecting templates

```bash
fm eject-templates               # writes script.tmpl, global.tmpl, lib.tmpl
fm eject-templates script lib    # only the given types
fm eject-templates --force       # overwrite previously ejected templates
```

Templates are written to `$XDG_CONFIG_HOME/funcs/templates` (default `~/.config/funcs/templates`). Existing files are skipped unless `--force` is passed. Templates use Go `text/template` with these fields: `.Name`, `.UpperName`, `.Description`, `.AliasName`, `.Type`, `.Shell`, `.Shebang`, `.FileName`, `.FilePath`, `.SourcePath`.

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

The interactive browser (`fm`) lists every file under `functions_dir`, including subfolders. Files outside `global`, `lib`, and `scripts` show up as `[function]`. Barrel files (`index.*`, `scripts/aliases.*`), hidden files, and `*.zwc` files are skipped. Symlinks are followed, so a stowed `~/.functions` works.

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
