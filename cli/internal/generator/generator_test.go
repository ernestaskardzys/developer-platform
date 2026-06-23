package generator_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/developer-platform/devctl/internal/generator"
)

func TestGenerateGo_CreatesExpectedFiles(t *testing.T) {
	dir := t.TempDir()
	ctx := generator.NewAppContext("my-service")

	if err := generator.GenerateGo(dir, ctx); err != nil {
		t.Fatalf("GenerateGo: %v", err)
	}

	expected := []string{
		"main.go",
		"main_test.go",
		"go.mod",
		"Dockerfile",
		"Makefile",
		".gitlab-ci.yml",
	}
	for _, f := range expected {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected file %s to exist: %v", f, err)
		}
	}
}

func TestGenerateGo_NoTmplExtensionInOutput(t *testing.T) {
	dir := t.TempDir()
	if err := generator.GenerateGo(dir, generator.NewAppContext("svc")); err != nil {
		t.Fatalf("GenerateGo: %v", err)
	}

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".tmpl") {
			t.Errorf("output file has .tmpl extension: %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking output dir: %v", err)
	}
}

func TestGenerateGo_SubstitutesAppName(t *testing.T) {
	dir := t.TempDir()
	ctx := generator.NewAppContext("awesome-svc")
	if err := generator.GenerateGo(dir, ctx); err != nil {
		t.Fatalf("GenerateGo: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dir, "main.go"))
	if err != nil {
		t.Fatalf("reading main.go: %v", err)
	}
	if !strings.Contains(string(content), "awesome-svc") {
		t.Errorf("main.go does not contain app name 'awesome-svc'")
	}
}

func TestGenerateGo_SubstitutesPort(t *testing.T) {
	dir := t.TempDir()
	if err := generator.GenerateGo(dir, generator.NewAppContext("svc")); err != nil {
		t.Fatalf("GenerateGo: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dir, "main.go"))
	if err != nil {
		t.Fatalf("reading main.go: %v", err)
	}
	if !strings.Contains(string(content), "8080") {
		t.Errorf("main.go does not contain default port 8080")
	}
}

func TestGeneratePython_CreatesExpectedFiles(t *testing.T) {
	dir := t.TempDir()
	ctx := generator.NewAppContext("my-api")

	if err := generator.GeneratePython(dir, ctx); err != nil {
		t.Fatalf("GeneratePython: %v", err)
	}

	expected := []string{
		"app.py",
		"Dockerfile",
		"Makefile",
		".gitlab-ci.yml",
		"requirements.txt",
		"requirements-dev.txt",
		"pytest.ini",
		filepath.Join("tests", "test_app.py"),
		filepath.Join("tests", "conftest.py"),
	}
	for _, f := range expected {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected file %s to exist: %v", f, err)
		}
	}
}

func TestGeneratePython_SubstitutesAppName(t *testing.T) {
	dir := t.TempDir()
	ctx := generator.NewAppContext("cool-api")
	if err := generator.GeneratePython(dir, ctx); err != nil {
		t.Fatalf("GeneratePython: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dir, "app.py"))
	if err != nil {
		t.Fatalf("reading app.py: %v", err)
	}
	if !strings.Contains(string(content), "cool-api") {
		t.Errorf("app.py does not contain app name 'cool-api'")
	}
}

func TestNewAppContext_Defaults(t *testing.T) {
	ctx := generator.NewAppContext("test-svc")
	if ctx.AppName != "test-svc" {
		t.Errorf("AppName: got %q, want %q", ctx.AppName, "test-svc")
	}
	if ctx.Port != 8080 {
		t.Errorf("Port: got %d, want 8080", ctx.Port)
	}
	if !strings.Contains(ctx.ModuleName, "test-svc") {
		t.Errorf("ModuleName %q does not contain app name", ctx.ModuleName)
	}
}
