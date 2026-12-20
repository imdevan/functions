---
title: add
description: Create a new script, global, or lib function
---

Create a new function file from its type's template and open it in your editor.
Scripts (default) go to scripts/ and get an alias in scripts/aliases, globals go to
global/ and are sourced from the index file, libs go to lib/.

### Example

```bash
funcs add deploy            # ~/.functions/scripts/deploy.zsh + alias deploy
funcs add greet -g          # ~/.functions/global/greet.zsh, sourced in index
funcs add strings -l        # ~/.functions/lib/strings.zsh
funcs add -i                # interactive form
```

## Usage

```bash
funcs add [name]
```

## Flags




| Flag | Type | Description |
|------|------|-------------|
| -a, --alias | string | alias name (scripts default to the script name) |
| -c, --config | string | config file path |
| -d, --description | string | function description |
| -e, --editor | bool | open the created file in your editor |
| -f, --force | bool | overwrite an existing function file |
| -g, --global | bool | create a global function (sourced in index) |
| -i, --interactive | bool | fill in details with an interactive form |
| -l, --lib | bool | create a lib function |
| -n, --no-editor | bool | do not open the created file in your editor |
| -s, --script | bool | create a script (aliased in scripts/aliases) |


## Source

See [add_cmd.go](https://github.com/imdevan/functions/blob/main/cmd/funcs/add_cmd.go) for implementation details.
