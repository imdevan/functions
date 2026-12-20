---
title: remove
description: Remove a function, script, or alias and update the barrels
---

Remove a global, lib, script, or alias and update the barrels: source lines
for the file are removed from the index and aliases pointing to it are
removed from scripts/aliases.

### Example

```bash
funcs remove deploy       # asks for confirmation
funcs rm deploy -f        # no confirmation
```

## Usage

```bash
funcs remove <name>
```

## Flags




| Flag | Type | Description |
|------|------|-------------|
| -c, --config | string | config file path |
| -f, --force | bool | skip confirmation |


## Source

See [remove_cmd.go](https://github.com/imdevan/functions/blob/main/cmd/funcs/remove_cmd.go) for implementation details.
