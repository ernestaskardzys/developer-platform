package infra_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/developer-platform/devctl/internal/infra"
)

// makeRepo creates a temp directory that looks like a git repo and returns
// both the repo root and an app directory inside it.
func makeRepo(t *testing.T, appName string) (repoDir, appDir string) {
	t.Helper()
	repoDir = t.TempDir()
	if err := os.MkdirAll(filepath.Join(repoDir, ".git"), 0o755); err != nil {
		t.Fatalf("creating .git: %v", err)
	}
	appDir = filepath.Join(repoDir, appName)
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		t.Fatalf("creating app dir: %v", err)
	}
	return
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(b)
}

// ── CreateAppTerragruntConfig ────────────────────────────────────────────────

func TestCreateAppTerragruntConfig_CreatesBothEnvs(t *testing.T) {
	repoDir, appDir := makeRepo(t, "my-service")

	if err := infra.CreateAppTerragruntConfig(appDir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, env := range []string{"staging", "production"} {
		path := filepath.Join(repoDir, "infrastructure", "live", env, "my-service", "app", "terragrunt.hcl")
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected %s/app/terragrunt.hcl to exist", env)
		}
	}
}

func TestCreateAppTerragruntConfig_StagingHasOneReplica(t *testing.T) {
	repoDir, appDir := makeRepo(t, "my-service")
	if err := infra.CreateAppTerragruntConfig(appDir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "staging", "my-service", "app", "terragrunt.hcl"))
	if !strings.Contains(content, "replicas         = 1") {
		t.Errorf("staging config should have replicas = 1, got:\n%s", content)
	}
}

func TestCreateAppTerragruntConfig_ProductionHasTwoReplicas(t *testing.T) {
	repoDir, appDir := makeRepo(t, "my-service")
	if err := infra.CreateAppTerragruntConfig(appDir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "production", "my-service", "app", "terragrunt.hcl"))
	if !strings.Contains(content, "replicas         = 2") {
		t.Errorf("production config should have replicas = 2, got:\n%s", content)
	}
}

func TestCreateAppTerragruntConfig_AppImageEnvVar(t *testing.T) {
	repoDir, appDir := makeRepo(t, "my-service")
	if err := infra.CreateAppTerragruntConfig(appDir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "staging", "my-service", "app", "terragrunt.hcl"))
	if !strings.Contains(content, `get_env("APP_IMAGE", "my-service:local")`) {
		t.Errorf("staging config missing APP_IMAGE env fallback, got:\n%s", content)
	}
}

func TestCreateAppTerragruntConfig_Idempotent(t *testing.T) {
	_, appDir := makeRepo(t, "my-service")

	if err := infra.CreateAppTerragruntConfig(appDir); err != nil {
		t.Fatalf("first call: %v", err)
	}
	if err := infra.CreateAppTerragruntConfig(appDir); err != nil {
		t.Fatalf("second call should not error: %v", err)
	}
}

// ── AddModule — Redis ────────────────────────────────────────────────────────

func TestAddModule_Redis_CreatesBothEnvs(t *testing.T) {
	repoDir, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "redis"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, env := range []string{"staging", "production"} {
		path := filepath.Join(repoDir, "infrastructure", "live", env, "svc", "redis", "terragrunt.hcl")
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected %s/redis/terragrunt.hcl to exist", env)
		}
	}
}

func TestAddModule_Redis_StagingUsesK8sModule(t *testing.T) {
	repoDir, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "redis"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "staging", "svc", "redis", "terragrunt.hcl"))
	if !strings.Contains(content, "modules/redis-k8s") {
		t.Errorf("staging redis config should reference modules/redis-k8s, got:\n%s", content)
	}
}

func TestAddModule_Redis_StagingHasCreateResourcesFalse(t *testing.T) {
	repoDir, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "redis"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "staging", "svc", "redis", "terragrunt.hcl"))
	if !strings.Contains(content, "create_resources") {
		t.Errorf("staging redis config missing create_resources, got:\n%s", content)
	}
	if !strings.Contains(content, "= false") {
		t.Errorf("staging redis create_resources should be unquoted false, got:\n%s", content)
	}
}

func TestAddModule_Redis_StagingHasNamespace(t *testing.T) {
	repoDir, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "redis"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "staging", "svc", "redis", "terragrunt.hcl"))
	if !strings.Contains(content, `"staging"`) {
		t.Errorf("staging redis config missing namespace = staging, got:\n%s", content)
	}
}

func TestAddModule_Redis_StagingNoLocalMode(t *testing.T) {
	repoDir, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "redis"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "staging", "svc", "redis", "terragrunt.hcl"))
	if strings.Contains(content, "local_mode") {
		t.Errorf("staging redis-k8s config must not contain local_mode, got:\n%s", content)
	}
	if strings.Contains(content, "use_localstack") {
		t.Errorf("staging redis-k8s config must not contain use_localstack, got:\n%s", content)
	}
}

func TestAddModule_Redis_ProductionUsesElastiCacheModule(t *testing.T) {
	repoDir, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "redis"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "production", "svc", "redis", "terragrunt.hcl"))
	if !strings.Contains(content, "modules/redis") || strings.Contains(content, "modules/redis-k8s") {
		t.Errorf("production redis config should reference modules/redis (not redis-k8s), got:\n%s", content)
	}
}

func TestAddModule_Redis_ProductionOmitsLocalOnlyVars(t *testing.T) {
	repoDir, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "redis"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "production", "svc", "redis", "terragrunt.hcl"))
	if strings.Contains(content, "create_resources") {
		t.Errorf("production redis config should not contain create_resources, got:\n%s", content)
	}
}

func TestAddModule_Redis_StagingAuthTokenUsesGetEnvWithFallback(t *testing.T) {
	repoDir, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "redis"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "staging", "svc", "redis", "terragrunt.hcl"))
	if !strings.Contains(content, `get_env("REDIS_AUTH_TOKEN_STAGING"`) {
		t.Errorf("staging redis config missing get_env for auth_token, got:\n%s", content)
	}
	if !strings.Contains(content, "local-dev-only-1234") {
		t.Errorf("staging redis config missing local fallback for auth_token, got:\n%s", content)
	}
}

func TestAddModule_Redis_ProductionAuthTokenNoFallback(t *testing.T) {
	repoDir, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "redis"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "production", "svc", "redis", "terragrunt.hcl"))
	if !strings.Contains(content, `get_env("REDIS_AUTH_TOKEN_PRODUCTION")`) {
		t.Errorf("production redis config missing get_env for auth_token, got:\n%s", content)
	}
	if strings.Contains(content, "local-dev-only-1234") {
		t.Errorf("production redis config must not contain dev fallback, got:\n%s", content)
	}
}

// ── AddModule — Kafka ────────────────────────────────────────────────────────

func TestAddModule_Kafka_StagingHasLocalContainer(t *testing.T) {
	repoDir, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "kafka"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "staging", "svc", "kafka", "terragrunt.hcl"))
	if !strings.Contains(content, "local_container") {
		t.Errorf("staging kafka config missing local_container, got:\n%s", content)
	}
}

func TestAddModule_Kafka_StagingHasLocalMode(t *testing.T) {
	repoDir, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "kafka"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "staging", "svc", "kafka", "terragrunt.hcl"))
	if !strings.Contains(content, "local_mode") {
		t.Errorf("staging kafka config missing local_mode, got:\n%s", content)
	}
}

// ── AddModule — Postgres ─────────────────────────────────────────────────────

func TestAddModule_Postgres_NoLocalMode(t *testing.T) {
	repoDir, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "postgres"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, env := range []string{"staging", "production"} {
		content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", env, "svc", "postgres", "terragrunt.hcl"))
		if strings.Contains(content, "local_mode") {
			t.Errorf("%s postgres config should not contain local_mode, got:\n%s", env, content)
		}
	}
}

// ── Misc ─────────────────────────────────────────────────────────────────────

func TestAddModule_UnknownModule_ReturnsError(t *testing.T) {
	_, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "nonexistent"); err == nil {
		t.Error("expected error for unknown module, got nil")
	}
}

func TestAddModule_Idempotent(t *testing.T) {
	_, appDir := makeRepo(t, "svc")
	if err := infra.AddModule(appDir, "redis"); err != nil {
		t.Fatalf("first call: %v", err)
	}
	if err := infra.AddModule(appDir, "redis"); err != nil {
		t.Fatalf("second call should not error: %v", err)
	}
}

func TestAddModule_OutsideGitRepo_ReturnsError(t *testing.T) {
	appDir := t.TempDir()
	if err := infra.AddModule(appDir, "redis"); err == nil {
		t.Error("expected error when not in a git repository, got nil")
	}
}

func TestAddModule_EnvVarNameUppercase(t *testing.T) {
	repoDir, appDir := makeRepo(t, "my-svc")
	if err := infra.AddModule(appDir, "redis"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := readFile(t, filepath.Join(repoDir, "infrastructure", "live", "staging", "my-svc", "redis", "terragrunt.hcl"))
	if strings.Contains(content, "MY-SVC") {
		t.Errorf("env var name should not contain hyphens, got:\n%s", content)
	}
	if !strings.Contains(content, "REDIS_AUTH_TOKEN_STAGING") {
		t.Errorf("env var name should be REDIS_AUTH_TOKEN_STAGING, got:\n%s", content)
	}
}
