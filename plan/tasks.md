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
use template files for adding a function, lib, or script. 

allow user to make and edit their own templates in ~/.config/funcs/templates



## Feature 4: command eject-templates

eject built in templates to ~/.config/funcs/templates
so that the user may edit them.
- [x] 4.1 `funcs eject-templates` writes script.tmpl, global.tmpl, lib.tmpl to `$XDG_CONFIG_HOME/funcs/templates`
- [x] 4.2 optional type args to eject only some templates (`funcs eject-templates script lib`)
- [x] 4.3 skip existing templates unless `-f/--force`
- [x] 4.4 document command and template fields in README
 
## Feature 5: remove

remove lgs, update barrel 


## Feature 7: sync
- update .functions/index file
  - check that files from lib, global, and, script/aliases are in index
  - check for sources of files that have been removed. 
    - prompt user for removal of file references
  - validate that all scripts have an alias in scripts/aliases
    - if a script does not have an alias create one with the script name as the alias name
    - check for aliases to files that have been removed. 
      - prompt user for removal of aliases as same time as prompt for file removal



## Feature 8: open
with arg: open lgs in editor
no arg: open .functions in editor
if possible on save and close: run sync
