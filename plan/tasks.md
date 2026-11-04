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
- [ ] 2.1 config options
  default_interactive = false
  default_func_type = script
  open_in_editor = true

- [ ] 2.2 cli input update
  funcs add name -> create script ~/.functions/scripts/name.zsh -> open in editor

- [ ] 2.3 flags
  types, only one of the following flags allowed
  -l lib flag
  -g global flag
  -s script flag

each type uses it's own template. and is added to it's own folder.
global: source in .functions/index
script: add alias to .functions/scripts/aliases.
lib: no additional change. just add to .functions/lib

- [ ] 2.4 templates

  - [ ] 2.4.1 add template for each function type
  - [ ] 2.4.2 templates should be embbedded like config /cmd/funcs/templates/config.toml.tmpl


- [ ] 2.5 form fields
  Value
  Function type. Horizontal select 1
  Description (optional)



## Feature 3: Add template files similar to config
use template files for adding a function, lib, or script. 

allow user to make and edit their own templates in .functions/config



## Feature 4: command eject-templates

eject built in templates to .config/functions/templates
so that the user may edit them.
 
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
