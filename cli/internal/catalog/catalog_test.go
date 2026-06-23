package catalog_test

import (
	"testing"

	"github.com/developer-platform/devctl/internal/catalog"
)

func TestGet_KnownModule(t *testing.T) {
	m, err := catalog.Get("redis")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Name != "redis" {
		t.Errorf("expected name redis, got %q", m.Name)
	}
	if m.TFModulePath == "" {
		t.Error("TFModulePath must not be empty")
	}
}

func TestGet_UnknownModule(t *testing.T) {
	_, err := catalog.Get("nonexistent-module")
	if err == nil {
		t.Fatal("expected error for unknown module, got nil")
	}
}

func TestList_NotEmpty(t *testing.T) {
	modules := catalog.List()
	if len(modules) == 0 {
		t.Error("catalog must have at least one module registered")
	}
}

func TestAllModulesHaveRequiredFields(t *testing.T) {
	for _, m := range catalog.List() {
		if m.Name == "" {
			t.Errorf("module has empty Name")
		}
		if m.Description == "" {
			t.Errorf("module %q has empty Description", m.Name)
		}
		if m.TFModulePath == "" {
			t.Errorf("module %q has empty TFModulePath", m.Name)
		}
	}
}

func TestAllVariablesHaveNames(t *testing.T) {
	for _, m := range catalog.List() {
		for _, v := range m.Variables {
			if v.Name == "" {
				t.Errorf("module %q has a variable with empty Name", m.Name)
			}
		}
	}
}

func TestLocalOnlyVariablesHaveDefaults(t *testing.T) {
	for _, m := range catalog.List() {
		for _, v := range m.Variables {
			if v.LocalOnly && v.Default == "" {
				t.Errorf("module %q: LocalOnly variable %q must have a Default (it is never set by CI)", m.Name, v.Name)
			}
		}
	}
}

func TestSecretVariablesAreNotLocalOnly(t *testing.T) {
	for _, m := range catalog.List() {
		for _, v := range m.Variables {
			if v.Secret && v.LocalOnly {
				t.Errorf("module %q: variable %q is both Secret and LocalOnly — production CI would never set it", m.Name, v.Name)
			}
		}
	}
}

func TestLocalModeModulesHaveLocalDefaults(t *testing.T) {
	for _, m := range catalog.List() {
		if !m.LocalMode {
			continue
		}
		for _, v := range m.Variables {
			if v.Secret && v.LocalDefault == "" {
				t.Errorf("module %q (LocalMode=true): secret variable %q should have a LocalDefault for local dev", m.Name, v.Name)
			}
		}
	}
}

func TestGet_ReturnsPointerToSameData(t *testing.T) {
	m, err := catalog.Get("redis")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m.Variables) == 0 {
		t.Error("redis module should have at least one variable")
	}
}

func TestKnownModulesExist(t *testing.T) {
	for _, name := range []string{"redis", "postgres", "kafka"} {
		if _, err := catalog.Get(name); err != nil {
			t.Errorf("expected module %q to be registered: %v", name, err)
		}
	}
}
