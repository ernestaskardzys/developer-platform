package generator

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"text/template"
)

//go:embed all:templates/go
var goTemplates embed.FS

// GenerateGo creates a Go app skeleton in the given output directory.
func GenerateGo(outputDir string, ctx AppContext) error {
	if err := renderTemplates(goTemplates, "templates/go", outputDir, ctx); err != nil {
		return err
	}
	return resolveGoDeps(outputDir)
}

// resolveGoDeps runs `go get` and `go mod tidy` to pin the redis client and generate go.sum.
func resolveGoDeps(dir string) error {
	for _, args := range [][]string{
		{"get", "github.com/redis/go-redis/v9"},
		{"mod", "tidy"},
	} {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("go %s: %w", args[0], err)
		}
	}
	return nil
}

// renderTemplates walks the embedded FS rooted at srcRoot and renders every
// .tmpl file into outputDir, stripping the .tmpl extension.
func renderTemplates(fsys embed.FS, srcRoot, outputDir string, ctx AppContext) error {
	return fs.WalkDir(fsys, srcRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(srcRoot, path)
		if err != nil {
			return err
		}

		// Strip .tmpl extension for the output filename
		destRel := rel
		if filepath.Ext(rel) == ".tmpl" {
			destRel = rel[:len(rel)-len(".tmpl")]
		}

		destPath := filepath.Join(outputDir, destRel)
		if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
			return fmt.Errorf("creating directory for %s: %w", destPath, err)
		}

		raw, err := fsys.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading template %s: %w", path, err)
		}

		tmpl, err := template.New(path).Delims("[[", "]]").Parse(string(raw))
		if err != nil {
			return fmt.Errorf("parsing template %s: %w", path, err)
		}

		f, err := os.Create(destPath)
		if err != nil {
			return fmt.Errorf("creating file %s: %w", destPath, err)
		}
		defer f.Close()

		if err := tmpl.Execute(f, ctx); err != nil {
			return fmt.Errorf("rendering template %s: %w", path, err)
		}

		fmt.Printf("  created %s\n", destRel)
		return nil
	})
}
