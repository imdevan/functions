---
title: eject-templates
description: Copy built-in function templates to the config dir for editing
---

Copy the built-in function templates (script, global, lib) to
$XDG_CONFIG_HOME/funcs/templates so they can be edited.
Existing files are left untouched unless --force is passed.

### Example

```bash
funcs eject-templates            # eject all templates
funcs eject-templates script     # eject only the script template
funcs eject-templates --force    # overwrite previously ejected templates
```

## Usage

```bash
funcs eject-templates [type...]
```

## Flags




| Flag | Type | Description |
|------|------|-------------|
| -f, --force | bool | overwrite templates that were already ejected |


## Source

See [eject_templates_cmd.go](https://github.com/imdevan/functions/blob/main/cmd/funcs/eject_templates_cmd.go) for implementation details.
