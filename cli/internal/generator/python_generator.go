package generator

import (
	"embed"
)

//go:embed all:templates/python
var pythonTemplates embed.FS

// GeneratePython creates a Python app skeleton in the given output directory.
func GeneratePython(outputDir string, ctx AppContext) error {
	return renderTemplates(pythonTemplates, "templates/python", outputDir, ctx)
}
