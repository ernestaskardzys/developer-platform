# Developer Platform

A monorepo containing the `devctl` CLI and the OpenTofu/Terragrunt infrastructure modules that back it.

## Architecture Decisions

- **Template delimiters `[[` / `]]` instead of `{{ }}`** — Go's default delimiters conflict with GitLab CI's `${{ }}` YAML syntax. All templates in `cli/internal/generator/templates/` use `Delims("[[", "]]")`.

- **`//go:embed all:templates/go`** — the `all:` prefix is required. Without it, `embed.FS` silently skips dotfiles (`.github/`, `.gitlab-ci.yml`), producing broken skeletons with no CI pipeline.

- **`APP_IMAGE` env var in generated `app/terragrunt.hcl`** — the generated config reads the image from `get_env("APP_IMAGE", "<app>:local")` instead of hardcoding it. This makes Terragrunt the single deploy mechanism; using `kubectl set image` separately causes state drift on the next apply.

- **`before_hook "import_if_exists"` in generated `app/terragrunt.hcl`** — auto-imports the k8s deployment into state if it already exists in the cluster. Without this, re-running apply on a service that was deployed outside Terraform fails with "deployment already exists".

- **Redis runs in kind, not Docker Compose** — `infrastructure/modules/redis-k8s/` deploys Redis as a Kubernetes Deployment + Service (`redis.staging.svc.cluster.local:6379`). This mirrors production where ElastiCache is also not on localhost. Per-app redis configs use `create_resources = false` to inherit the platform endpoint without creating their own pods. The docker-compose `redis` service has been removed.

- **Secrets via `get_env()` with `LocalDefault`** — staging configs emit `get_env("SECRET_NAME", "local-dev-only-fallback")` so local dev works without setting env vars. Production configs emit bare `get_env("SECRET_NAME")` with no fallback, which fails loudly if the secret is missing. The fallback is set in `catalog.go` as `LocalDefault`.

## Adding a New Infrastructure Module

Three files required — the CLI picks up the rest automatically:

1. `infrastructure/modules/<name>/` — `main.tf`, `variables.tf`, `outputs.tf`, `locals.tf`
2. `infrastructure/live/staging/<name>/terragrunt.hcl` and `…/production/<name>/terragrunt.hcl`
3. `cli/internal/catalog/catalog.go` — add entry to `Registry`

Step 3 is the non-obvious one. Skipping it means `devctl infra list` won't show the module and `devctl infra add <name>` will error.

Variables marked `LocalOnly: true` must have a `Default` — they are never set by CI, only emitted in staging configs.

## CI/CD Pipeline Design

### Stage flow

```
lint → test → build → deploy-staging → deploy-production (manual)
```

`deploy-production` has `when: manual` and `needs: [deploy-staging]` — the button does not appear until staging succeeds, and someone must click it. This applies to both the platform monorepo (`infra:deploy-production` in `.gitlab/ci/infra.yml`) and every generated app pipeline.

### Required CI variables per project

| Variable | Used by |
|---|---|
| `REGISTRY` / `REGISTRY_USERNAME` / `REGISTRY_PASSWORD` | `build` job |
| `STAGING_AWS_ACCESS_KEY_ID` / `STAGING_AWS_SECRET_ACCESS_KEY` | `deploy-staging` |
| `STAGING_KUBECONFIG` (base64-encoded) | `deploy-staging` |
| `PRODUCTION_AWS_ACCESS_KEY_ID` / `PRODUCTION_AWS_SECRET_ACCESS_KEY` | `deploy-production` |
| `PRODUCTION_KUBECONFIG` (base64-encoded) | `deploy-production` |

App-specific secrets (e.g. `REDIS_AUTH_TOKEN_STAGING`) are printed by `devctl infra add` when you add a module.

### Change-detection rules

The platform monorepo uses `rules: changes:` so CLI jobs only run when `cli/**/*` changes and infra jobs only run when `infrastructure/**/*` changes. App pipelines have no change-detection (every push runs the full chain).

## Gotchas & Warnings

- **Stale `.terraform.lock.hcl` after provider constraint changes** — lock files live in `infrastructure/live/<env>/<service>/<module>/` alongside the `terragrunt.hcl`, not just in `.terragrunt-cache`. When changing a provider version constraint in `root.hcl`, delete all lock files in the `live/` tree (`find infrastructure/live -name ".terraform.lock.hcl" | grep -v terragrunt-cache | xargs rm`) so `tofu init` re-locks with the new constraint.

- **`root.hcl` injects the kubernetes provider into every module** — even modules that don't use k8s (redis, kafka). This is why lock files in redis/kafka dirs contain a kubernetes entry. It means all modules require kind to be reachable when `tofu init` resolves providers.

- **Kind "already running" but API server dead** — after a Docker restart or machine sleep, `kind get clusters` still lists the cluster but its API server process is gone. `make kind-up` will report "already running" and skip recreation. Fix: `make kind-down && make kind-up`.

- **`LOCALSTACK=true make infra-apply-staging` requires both LocalStack and kind** — `run --all apply` applies all modules including `app/` (k8s resources). Run `make local-up` first, which starts LocalStack, creates the kind cluster, and creates the `staging` namespace.

## Development

### Non-obvious Commands

```bash
# Start full local stack: LocalStack + kind cluster + staging namespace
make local-up

# Tear everything down
make local-down

# Deploy all modules for one service (image falls back to <app>:local)
cd infrastructure/live/staging/<app>
LOCALSTACK=true terragrunt run --all apply --non-interactive

# CI equivalent — pass registry image
APP_IMAGE=registry.example.com/my-service:abc123 \
  terragrunt run --all apply --non-interactive
```

### Local Services

docker-compose services (started by `make local-up` / `docker compose up`):

| Service    | Port  | Credentials |
|------------|-------|-------------|
| Kafka      | 9092  | no auth (KRaft mode) |
| Postgres   | 5432  | user: `postgres` / password: `localdevpassword1234` |
| LocalStack | 4566  | key/secret: `test` / `test` |

Kubernetes services (deployed into kind by `make infra-apply-staging`):

| Service | DNS | Credentials |
|---------|-----|-------------|
| Redis | `redis.staging.svc.cluster.local:6379` | password: `local-dev-only-1234` (or `$REDIS_AUTH_TOKEN_STAGING`) |
