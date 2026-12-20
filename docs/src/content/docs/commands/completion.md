---
title: completion
description: Generate shell completion scripts
---

Examples:
  funcs completion bash > /etc/bash_completion.d/funcs
  funcs completion zsh > ~/.zsh/completion/_funcs
  funcs completion fish > ~/.config/fish/completions/funcs.fish
  funcs completion powershell > funcs.ps1

## Usage

```bash
funcs completion [bash|zsh|fish|powershell]
```

## Source

See [completion.go](https://github.com/imdevan/functions/blob/main/cmd/funcs/completion.go) for implementation details.
