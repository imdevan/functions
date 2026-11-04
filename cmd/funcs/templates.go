package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"text/template"

	"github.com/funcs/internal/domain"
	"github.com/funcs/internal/utils"
)

//go:embed templates/global.tmpl
var globalTemplateContent string

//go:embed templates/lib.tmpl
var libTemplateContent string

//go:embed templates/script.tmpl
var scriptTemplateContent string

// builtinTemplates returns the embedded templates used to create each function type.
func builtinTemplates() map[domain.FunctionType]string {
	return map[domain.FunctionType]string{
		domain.TypeGlobal: globalTemplateContent,
		domain.TypeLib:    libTemplateContent,
		domain.TypeScript: scriptTemplateContent,
	}
}

// templateFileName returns the file name a function type's template is stored as.
func templateFileName(fnType domain.FunctionType) string {
	return fnType.Label() + ".tmpl"
}

// loadFunctionTemplates returns the template for each function type, preferring
// a user template in dir (e.g. ejected with `eject-templates`) over the built-in.
// User templates are parsed up front so mistakes are reported with their path.
func loadFunctionTemplates(dir string) (map[domain.FunctionType]string, error) {
	templates := builtinTemplates()
	for _, fnType := range domain.FileTypes {
		path := filepath.Join(dir, templateFileName(fnType))
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read template %s: %w", path, err)
		}
		if _, err := template.New(path).Parse(string(data)); err != nil {
			return nil, fmt.Errorf("invalid template %s: %w", path, err)
		}
		templates[fnType] = string(data)
	}
	return templates, nil
}

// functionTemplates returns the templates used by `add`: user templates from
// the config templates dir where present, built-ins otherwise.
func functionTemplates() (map[domain.FunctionType]string, error) {
	return loadFunctionTemplates(utils.TemplatesDirGlobal())
}
