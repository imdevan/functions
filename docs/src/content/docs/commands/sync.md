---
title: sync
description: Update the index and script aliases to match the functions dir
---

Bring the barrels in line with the files in the functions dir: source
globals and scripts/aliases in the index, add an alias for every script
that has none, and (after confirmation) remove index lines and aliases
that point to files that no longer exist.

### Example

```bash
funcs sync            # prompt before removing stale references
funcs sync --dry-run  # show what would change
funcs sync -y         # apply everything without prompting
```

## Usage

```bash
funcs sync
```

## Flags




| Flag | Type | Description |
|------|------|-------------|
| -c, --config | string | config file path |
| -n, --dry-run | bool | show changes without applying them |
| -y, --yes | bool | remove stale references without prompting |


## Source

See [sync_cmd.go](https://github.com/imdevan/functions/blob/main/cmd/funcs/sync_cmd.go) for implementation details.
