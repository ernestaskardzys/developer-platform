# Developer Platform

A monorepo containing the `devctl` CLI tool and the infrastructure modules that back it.

## What's included

| Component | Purpose |
|---|---|
| `cli/` | `devctl` CLI — generates app skeletons and manages infra configs |
| `infrastructure/modules/` | Reusable OpenTofu modules (k8s-app, redis-k8s, redis, postgres, kafka) |
| `infrastructure/live/` | Terragrunt configs for staging and production |
| `.github/workflows/` | CI pipelines for the CLI and infrastructure |

---

## Prerequisites

```bash
docker          # Docker Desktop or equivalent
kind            # local Kubernetes cluster
kubectl         # Kubernetes CLI
terragrunt      # >= 1.0  (run-all syntax)
tofu            # OpenTofu (Terraform-compatible)
awscli          # AWS CLI (used with LocalStack)
go              # Go 1.24+  (for Go apps)
python3 + pip   # Python 3.12+  (for Python apps)
```

---

## Local environment setup

**Start LocalStack, kind cluster, and create the S3 state bucket:**
```bash
make local-up
```

> If kind reports "already running" but commands fail (happens after Docker restart or machine sleep), run `make kind-down && make kind-up` to recreate the cluster.

---

## Build the CLI

```bash
make cli-build
# binary: cli/bin/devctl
```

---

## Deploy a new application

### 1. Generate the app skeleton

```bash
./cli/bin/devctl new go my-service
# or
./cli/bin/devctl new python my-service
```

This creates `my-service/` with:
- HTTP server with `/health` and `/api/hello` endpoints
- Unit tests
- `Dockerfile` (multi-stage build)
- `Makefile` (build, run, test targets)
- `.gitlab-ci.yml` (lint → test → build → deploy pipeline)

It also automatically creates the Terragrunt live configs:
```
infrastructure/live/staging/my-service/app/terragrunt.hcl
infrastructure/live/production/my-service/app/terragrunt.hcl
```

### 2. Run tests

```bash
# Go
cd my-service && go test ./... -v

# Python
cd my-service && pip install -r requirements-dev.txt && pytest tests/ -v
```

### 3. Build and load the image into kind

```bash
docker build -t my-service:local my-service/
kind load docker-image my-service:local --name developer-platform
```

### 4. Deploy to the local cluster

```bash
cd infrastructure/live/staging/my-service
AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 \
  LOCALSTACK=true terragrunt run --all apply --non-interactive
```

This applies all modules for the service: `app/` (k8s deployment) plus any infra modules you've added (redis, kafka, etc.).

### 5. Verify the pod is running

```bash
kubectl get pods -n staging
# NAME                          READY   STATUS    RESTARTS   AGE
# my-service-xxxxxxxxxx-xxxxx   1/1     Running   0          10s
```

### 6. Test the endpoints

```bash
kubectl port-forward svc/my-service 8080:80 -n staging
```

In another terminal:
```bash
curl http://localhost:8080/health
# {"status":"ok"}

curl http://localhost:8080/api/hello
# {"message":"Hello, world!","service":"my-service"}
```

---

## Test the sample apps (go-hello and ernestas-service)

Both sample apps write a random number to Redis with a 60-second TTL on each `/api/hello` call.

**Build and load images:**
```bash
docker build -t go-hello:local go-hello
docker build -t ernestas-service:local ernestas-service
kind load docker-image go-hello:local --name developer-platform
kind load docker-image ernestas-service:local --name developer-platform
```

**Deploy all staging infrastructure:**
```bash
cd infrastructure/live/staging
AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 \
  LOCALSTACK=true terragrunt run --all apply --non-interactive
```

**Test the endpoints:**
```bash
kubectl port-forward svc/go-hello 9091:80 -n staging &
curl http://localhost:9091/api/hello
# {"message":"Hello, world!","redis_key":"hello:...","redis_value":...,"service":"go-hello"}

kubectl port-forward svc/ernestas-service 9092:80 -n staging &
curl http://localhost:9092/api/hello
# {"message":"Hello, world!","redis_key":"hello:...","redis_value":...,"service":"ernestas-service"}
```

**Verify the Redis key and TTL** (replace `<redis_key>` with the value from the response):
```bash
kubectl exec -n staging deploy/redis -- redis-cli -a local-dev-only-1234 GET <redis_key>
kubectl exec -n staging deploy/redis -- redis-cli -a local-dev-only-1234 TTL <redis_key>
# TTL should be between 1–60
```

---

## Update a running deployment (re-deploy)

After changing app code, rebuild the image and re-apply:

```bash
docker build -t my-service:local my-service/
kind load docker-image my-service:local --name developer-platform

cd infrastructure/live/staging/my-service
AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 \
  LOCALSTACK=true terragrunt run --all apply --non-interactive
```

In CI, the `deploy-staging` job sets `APP_IMAGE=$REGISTRY/my-service:$CI_COMMIT_SHA` before running the same `terragrunt run --all apply`. This updates the k8s deployment image and applies any new infra module configs in one step.

---

## Add an infrastructure module to an app

```bash
./cli/bin/devctl infra list                            # see available modules
./cli/bin/devctl infra add redis --app=my-service      # creates the live configs
```

This creates `infrastructure/live/staging/my-service/redis/terragrunt.hcl` (and the production equivalent). In staging, the service connects to the shared platform Redis running in kind at `redis.staging.svc.cluster.local:6379`. In production, it points to an ElastiCache cluster.

Apply everything for the service at once:

```bash
cd infrastructure/live/staging/my-service
AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 \
  LOCALSTACK=true terragrunt run --all apply --non-interactive
```

Available modules: `redis`, `postgres`, `kafka`.

> **Shared platform instances**: In staging, all services share a single Redis (deployed to kind) and Kafka (Docker container) managed by `infrastructure/live/staging/redis/` and `infrastructure/live/staging/kafka/`. These are deployed automatically when running `terragrunt run --all apply` from `infrastructure/live/staging/`.

---

## Run all tests

```bash
make cli-test       # CLI unit tests
make infra-test     # OpenTofu module tests (no credentials needed)
```

---

## Tear down

```bash
kill %1 %2          # stop any active port-forwards
make local-down     # stop LocalStack + delete the kind cluster
```
