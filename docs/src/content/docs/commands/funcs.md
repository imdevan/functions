---
title: funcs
description: function manager
---

function manager

## Usage

```bash
funcs
```

## Flags




| Flag | Type | Description |
|------|------|-------------|
| -a, --add | bool | interactive add function form |
| -c, --config | string | config file path |
| -i, --interactive | bool | interactive alias/function browser |
| -v, --version | bool | print version information |
| -y, --yes | bool | create a missing function without asking |


## Available Commands


- [`add`](/commands/add) - Create a new script, global, or lib function
- [`completion`](/commands/completion) - Generate shell completion scripts
- [`config`](/commands/config) - View or edit configuration
- [`config-init`](/commands/config-init) - Generate a default config file
- [`edit`](/commands/edit) - Edit a function, script, or alias in your editor
- [`eject-templates`](/commands/eject-templates) - Copy built-in function templates to the config dir for editing
- [`import`](/commands/import) - Import aliases from a file or folder
- [`list`](/commands/list) - List all aliases
- [`open`](/commands/open) - Open a function, script, or alias file in your editor
- [`remove`](/commands/remove) - Remove a function, script, or alias and update the barrels
- [`run`](/commands/run) - Search for script name and execute it
- [`search`](/commands/search) - Search functions and aliases
- [`sync`](/commands/sync) - Update the index and script aliases to match the functions dir

## Source

See [root.go](https://github.com/imdevan/functions/blob/main/cmd/funcs/root.go) for implementation details.
