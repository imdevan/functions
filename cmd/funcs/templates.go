package main

import (
	_ "embed"

	"github.com/funcs/internal/domain"
)

//go:embed templates/global.tmpl
var globalTemplateContent string

//go:embed templates/lib.tmpl
var libTemplateContent string

//go:embed templates/script.tmpl
var scriptTemplateContent string

// functionTemplates returns the built-in templates used to create each function type.
func functionTemplates() map[domain.FunctionType]string {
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
