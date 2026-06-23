.PHONY: help local-up local-down localstack-up localstack-down kind-up kind-down infra-lint infra-test infra-apply-staging cli-build cli-test test

CLUSTER_NAME := developer-platform
KUBECONFIG_PATH := $(HOME)/.kube/config

help:
	@echo "Developer Platform - available targets:"
	@echo "  local-up             Start LocalStack + kind cluster (run this before infra-apply-staging)"
	@echo "  local-down           Stop LocalStack + delete kind cluster"
	@echo "  localstack-up        Start LocalStack only"
	@echo "  localstack-down      Stop LocalStack"
	@echo "  kind-up              Create local k8s cluster (kind, idempotent)"
	@echo "  kind-down            Delete local k8s cluster"
	@echo "  infra-lint           Lint all infrastructure"
	@echo "  infra-test           Run OpenTofu module tests (no credentials needed)"
	@echo "  infra-apply-staging  Apply staging infrastructure (requires local-up first)"
	@echo "  cli-build            Build the devctl CLI"
	@echo "  cli-test             Run CLI tests"
	@echo "  test                 Run all tests (infra + CLI)"

test: infra-test cli-test

local-up: localstack-up kind-up create-state-bucket
	@echo "Local environment is ready. Run: LOCALSTACK=true make infra-apply-staging"

local-down: localstack-down kind-down

localstack-up:
	docker compose up -d localstack
	@echo "Waiting for LocalStack to be ready..."
	@until curl -sf http://localhost:4566/_localstack/info > /dev/null 2>&1; do sleep 1; done
	@echo "LocalStack is ready."

create-state-bucket:
	@AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_DEFAULT_REGION=us-east-1 \
		aws s3 mb s3://developer-platform-tfstate-local --endpoint-url http://localhost:4566 2>/dev/null \
		&& echo "State bucket created." || echo "State bucket already exists."

localstack-down:
	docker compose down

kind-up:
	@kind get clusters 2>/dev/null | grep -q "^$(CLUSTER_NAME)$$" \
		&& echo "Kind cluster '$(CLUSTER_NAME)' already running." \
		|| (kind create cluster --name $(CLUSTER_NAME) --kubeconfig $(KUBECONFIG_PATH) && echo "Kind cluster '$(CLUSTER_NAME)' is ready.")
	@kubectl create namespace staging --dry-run=client -o yaml | kubectl apply -f - 2>/dev/null || true

kind-down:
	kind delete cluster --name $(CLUSTER_NAME)

infra-lint:
	cd infrastructure && tflint --recursive
	cd infrastructure && terragrunt hclfmt --check --diff --terragrunt-working-dir live

infra-test:
	@for dir in infrastructure/modules/*/; do \
		module=$$(basename "$$dir"); \
		if [ -d "$$dir/tests" ]; then \
			echo "=== Testing module: $$module ==="; \
			(cd "$$dir" && tofu init -backend=false -input=false -no-color > /dev/null && tofu test -no-color) || exit 1; \
		fi; \
	done

infra-apply-staging:
	cd infrastructure/live/staging && LOCALSTACK=true terragrunt run --all apply --non-interactive

cli-build:
	cd cli && go build -o bin/devctl ./main.go

cli-test:
	cd cli && go test ./...
