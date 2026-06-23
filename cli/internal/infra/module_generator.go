package infra

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/developer-platform/devctl/internal/catalog"
)

const appTerragruntTmpl = `include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../../../modules/k8s-app"

  # Import k8s resources that exist in the cluster but have no state entry.
  # Runs before apply; safe to fail (resource already in state = no-op).
  before_hook "import_if_exists" {
    commands = ["apply"]
    execute  = ["bash", "-c",
      "kubectl get deploy {{.AppName}} -n {{.Env}} &>/dev/null && terragrunt import kubernetes_deployment.this {{.Env}}/{{.AppName}} 2>/dev/null || true"
    ]
  }
}

dependency "redis" {
  config_path = "../redis"
}

inputs = {
  name             = "{{.AppName}}"
  environment      = "{{.Env}}"
  namespace        = "{{.Env}}"
  image            = get_env("APP_IMAGE", "{{.AppName}}:local")
  replicas         = {{.Replicas}}
  create_namespace = false
  container_port   = 8080

  env_vars = {
    PORT           = "8080"
    ENVIRONMENT    = "{{.Env}}"
    REDIS_ADDR     = "${dependency.redis.outputs.endpoint}:${dependency.redis.outputs.port}"
    REDIS_PASSWORD = {{if eq .Env "staging"}}get_env("REDIS_AUTH_TOKEN_STAGING", "local-dev-only-1234"){{else}}get_env("REDIS_AUTH_TOKEN_PRODUCTION"){{end}}
  }
}
`

type appTmplData struct {
	AppName  string
	Env      string
	Replicas int
}

// CreateAppTerragruntConfig generates infrastructure/live/<env>/<appName>/app/terragrunt.hcl
// for both staging and production. The image is read from the APP_IMAGE env var at apply time,
// defaulting to "<appName>:local" for local development.
func CreateAppTerragruntConfig(appDir string) error {
	appName := filepath.Base(appDir)

	repoRoot, err := findRepoRoot(appDir)
	if err != nil {
		return fmt.Errorf("could not find repo root (are you inside a git repository?): %w", err)
	}

	tmpl, err := template.New("app-terragrunt").Parse(appTerragruntTmpl)
	if err != nil {
		return fmt.Errorf("parsing app terragrunt template: %w", err)
	}

	envReplicas := map[string]int{"staging": 1, "production": 2}
	for env, replicas := range envReplicas {
		dir := filepath.Join(repoRoot, "infrastructure", "live", env, appName, "app")
		path := filepath.Join(dir, "terragrunt.hcl")

		if _, err := os.Stat(path); err == nil {
			fmt.Printf("  %s already exists — skipping\n", relPath(repoRoot, path))
			continue
		}

		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("creating directory %s: %w", dir, err)
		}

		f, err := os.Create(path)
		if err != nil {
			return fmt.Errorf("creating %s: %w", path, err)
		}

		data := appTmplData{AppName: appName, Env: env, Replicas: replicas}
		if err := tmpl.Execute(f, data); err != nil {
			f.Close()
			return fmt.Errorf("rendering %s: %w", path, err)
		}
		f.Close()

		fmt.Printf("  created %s\n", relPath(repoRoot, path))
	}

	return nil
}

// terragruntTmpl renders a Terragrunt HCL config for a single env/module combination.
// .LocalMode controls the localstack locals block (kafka-style modules that use LOCALSTACK).
// .Vars is the effective variable list for this env (already resolved from catalog).
// .ModulePath is the effective TF module path for this env.
const terragruntTmpl = `include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../../../{{.ModulePath}}"
}
{{if .LocalMode}}
locals {
  use_localstack = get_env("LOCALSTACK", "false") == "true"
}
{{end}}
inputs = {
  name        = "{{.AppName}}"
  environment = "{{.Env}}"

{{- range .Vars}}
{{- if and .LocalOnly (eq $.Env "production")}}{{/* skip staging-only vars in production */}}
{{- else if .Secret}}
{{- if and (eq $.Env "staging") .LocalDefault}}
  {{printf "%-20s" .Name}} = get_env("{{envVarName $.ModName .Name $.Env}}", "{{.LocalDefault}}")
{{- else}}
  {{printf "%-20s" .Name}} = get_env("{{envVarName $.ModName .Name $.Env}}")
{{- end}}
{{- else if .Default}}
{{- if .BoolType}}
  {{printf "%-20s" .Name}} = {{.Default}}
{{- else}}
  {{printf "%-20s" .Name}} = "{{.Default}}"
{{- end}}
{{- else}}
  {{printf "%-20s" .Name}} = ""  # required
{{- end}}
{{- end}}
{{- if .LocalMode}}
  local_mode           = local.use_localstack
{{- end}}
}
`

type tmplData struct {
	AppName    string
	Env        string
	ModName    string             // module name (for env var generation)
	ModulePath string             // effective TF module path for this env
	Vars       []catalog.Variable // effective variable list for this env
	LocalMode  bool
}

// AddModule creates terragrunt live configs for the given module and prints
// the secret env vars that must be set in CI.
func AddModule(appDir string, moduleName string) error {
	mod, err := catalog.Get(moduleName)
	if err != nil {
		return err
	}

	appName := filepath.Base(appDir)

	repoRoot, err := findRepoRoot(appDir)
	if err != nil {
		return fmt.Errorf("could not find repo root (are you inside a git repository?): %w", err)
	}

	funcMap := template.FuncMap{
		"envVarName": envVarName,
	}
	tmpl, err := template.New("terragrunt").Funcs(funcMap).Parse(terragruntTmpl)
	if err != nil {
		return fmt.Errorf("parsing template: %w", err)
	}

	for _, env := range []string{"staging", "production"} {
		dir := filepath.Join(repoRoot, "infrastructure", "live", env, appName, moduleName)
		path := filepath.Join(dir, "terragrunt.hcl")

		if _, err := os.Stat(path); err == nil {
			fmt.Printf("  %s already exists — skipping\n", relPath(repoRoot, path))
			continue
		}

		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("creating directory %s: %w", dir, err)
		}

		f, err := os.Create(path)
		if err != nil {
			return fmt.Errorf("creating %s: %w", path, err)
		}

		modulePath := mod.TFModulePath
		vars := mod.Variables
		localMode := mod.LocalMode && env == "staging"

		if env == "staging" && mod.StagingTFModulePath != "" {
			modulePath = mod.StagingTFModulePath
		}
		if env == "staging" && len(mod.StagingVariables) > 0 {
			vars = mod.StagingVariables
			localMode = false // k8s-mode staging doesn't use LOCALSTACK
		}

		data := tmplData{
			AppName:    appName,
			Env:        env,
			ModName:    mod.Name,
			ModulePath: modulePath,
			Vars:       vars,
			LocalMode:  localMode,
		}
		if err := tmpl.Execute(f, data); err != nil {
			f.Close()
			return fmt.Errorf("rendering %s: %w", path, err)
		}
		f.Close()

		fmt.Printf("  created %s\n", relPath(repoRoot, path))
	}

	// Print all secrets that must be configured in CI
	stagingVars := mod.Variables
	if len(mod.StagingVariables) > 0 {
		stagingVars = mod.StagingVariables
	}

	seen := map[string]bool{}
	var secrets []string
	for _, v := range stagingVars {
		if v.Secret {
			if name := envVarName(mod.Name, v.Name, "staging"); !seen[name] {
				secrets = append(secrets, name)
				seen[name] = true
			}
		}
	}
	for _, v := range mod.Variables {
		if v.Secret {
			if name := envVarName(mod.Name, v.Name, "production"); !seen[name] {
				secrets = append(secrets, name)
				seen[name] = true
			}
		}
	}

	if len(secrets) > 0 {
		fmt.Println("\nSecrets to set in CI (Settings → CI/CD → Variables):")
		for _, s := range secrets {
			fmt.Printf("  %s\n", s)
		}
	}

	fmt.Printf("\nTo deploy:\n")
	fmt.Printf("  cd infrastructure/live/staging/%s/%s\n", appName, moduleName)
	fmt.Printf("  terragrunt apply --auto-approve\n")

	return nil
}

func findRepoRoot(dir string) (string, error) {
	current, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(current, ".git")); err == nil {
			return current, nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", fmt.Errorf("reached filesystem root")
		}
		current = parent
	}
}

func relPath(base, target string) string {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return target
	}
	return rel
}

func envVarName(module, variable, env string) string {
	parts := strings.ToUpper(module + "_" + variable + "_" + env)
	return strings.ReplaceAll(parts, "-", "_")
}
