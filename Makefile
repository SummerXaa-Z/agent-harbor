SHELL := /bin/bash

PNPM ?= ./scripts/pnpm.sh
GOVULNCHECK_VERSION ?= v1.6.0
FUZZ_TIME ?= 5s

GO_FILES := $(shell git ls-files '*.go')

SCENARIO_SCRIPTS := \
	scripts/scenario-core-journey.sh \
	scripts/scenario-governance-loop.sh \
	scripts/scenario-registry-cleanup.sh \
	scripts/scenario-mcp-policy.sh \
	scripts/scenario-credential-redaction.sh \
	scripts/scenario-retry-config.sh \
	scripts/scenario-runtime-metrics.sh \
	scripts/scenario-harbor-policy.sh \
	scripts/scenario-credential-rotation.sh \
	scripts/scenario-management-audit.sh \
	scripts/scenario-route-policies.sh \
	scripts/scenario-route-policy-retry.sh \
	scripts/scenario-transactional-audit.sh \
	scripts/scenario-mcp-capability-governance.sh \
	scripts/scenario-data-permission-enforcement.sh \
	scripts/scenario-tenant-hierarchy.sh \
	scripts/scenario-permission-package-approval.sh \
	scripts/scenario-ai-admin-browser-journey.sh \
	scripts/scenario-web-console-production-journey.sh \
	scripts/scenario-production-hardening.sh \
	scripts/scenario-admin-tenant-boundary.sh \
	scripts/scenario-admin-access-management.sh \
	scripts/scenario-tenant-permission-center.sh \
	scripts/demo.sh \
	scripts/evaluation-readiness.sh \
	scripts/scenario-tenant-access-profile.sh \
	scripts/scenario-self-access-profile.sh

SCENARIO_SCRIPT_LIBS := \
	scripts/lib/ports.sh \
	scripts/pnpm.sh

.PHONY: help check release-check dependency-audit fmt gofmt-check test test-fresh test-race test-fuzz vet build frontend-deps frontend-lint frontend-test frontend-build real-mcp-deps makefile-targets-test evaluation-readiness-test scenario-scripts-lint github-config-lint test-postgres test-postgres-race test-postgres-notice run mock-mcp real-mcp demo evaluation-readiness core-journey scenario-permission-package-approval ai-admin-browser-journey web-console-production-journey production-hardening scenario-admin-tenant-boundary scenario-admin-access-management scenario-tenant-permission-center scenario-harbor-policy scenario-all

help:
	@printf 'AgentHarbor developer targets\n'
	@printf '\n'
	@printf '  make check                 Run local backend, frontend, and scenario-script checks\n'
	@printf '  make release-check         Run uncached release/merge readiness checks\n'
	@printf '  make dependency-audit      Scan Go and pnpm lockfiles for known vulnerabilities\n'
	@printf '  make fmt                   Format Go files with gofmt\n'
	@printf '  make gofmt-check           Verify Go files are gofmt-formatted\n'
	@printf '  make test                  Run Go tests\n'
	@printf '  make test-fresh            Run uncached Go tests\n'
	@printf '  make test-race             Run Go tests with the race detector\n'
	@printf '  make test-fuzz             Fuzz security boundaries for FUZZ_TIME per target\n'
	@printf '  make vet                   Run go vet\n'
	@printf '  make build                 Build Go packages\n'
	@printf '  make frontend-deps         Install pinned frontend dependencies\n'
	@printf '  make frontend-lint         Lint frontend sources\n'
	@printf '  make frontend-test         Run frontend unit tests\n'
	@printf '  make frontend-build        Build frontend assets\n'
	@printf '  make makefile-targets-test Verify Makefile release-gate dependencies\n'
	@printf '  make evaluation-readiness-test Verify external evaluator pack generation\n'
	@printf '  make scenario-harbor-policy End-to-end harbor.yaml policy scenario (needs PostgreSQL)\n'
	@printf '  make scenario-scripts-lint Syntax-check scenario scripts\n'
	@printf '  make github-config-lint    Parse-check GitHub YAML configuration\n'
	@printf '  make test-postgres         Run store tests using AGENT_HARBOR_TEST_DATABASE_URL\n'
	@printf '  make test-postgres-race    Run PostgreSQL store tests with the race detector\n'
	@printf '  make test-postgres-notice  Report whether PostgreSQL integration tests run in this environment\n'
	@printf '  make run                   Start the local API server\n'
	@printf '  make mock-mcp              Start the dependency-free mock MCP server for low-level tests\n'
	@printf '  make real-mcp              Start the local official SDK MCP demo server\n'
	@printf '  make demo                  Start API, real MCP, and web console for first-run evaluation\n'
	@printf '  make approval-loop         Verify approval, real MCP calls, isolation, revocation and audit offline\n'
	@printf '  make approval-browser      Exercise the console in local Playwright WebKit (no installs)\n'
	@printf '  make evaluation-readiness  Generate the external evaluator walkthrough and feedback pack\n'
	@printf '  make core-journey          Run the 10-minute local core journey scenario\n'
	@printf '  make scenario-permission-package-approval Run the local approval-required permission package scenario\n'
	@printf '  make ai-admin-browser-journey Run the browser-facing AI Admin approval journey release gate\n'
	@printf '  make web-console-production-journey Run the web console production journey smoke gate\n'
	@printf '  make production-hardening  Run the production safety baseline gate\n'
	@printf '  make scenario-admin-tenant-boundary Run scoped admin tenant/workspace boundary gate\n'
	@printf '  make scenario-admin-access-management Run managed administrator lifecycle gate\n'
	@printf '  make scenario-tenant-permission-center Run tenant permission center projection gate\n'
	@printf '  make scenario-all          Run all scenarios against BASE_URL\n'

check: gofmt-check test test-postgres-notice vet build makefile-targets-test evaluation-readiness-test frontend-lint frontend-test frontend-build scenario-scripts-lint github-config-lint

release-check: gofmt-check test-fresh test-race test-fuzz test-postgres-notice vet build production-hardening scenario-permission-package-approval ai-admin-browser-journey web-console-production-journey scenario-admin-tenant-boundary scenario-admin-access-management scenario-tenant-permission-center scenario-harbor-policy makefile-targets-test evaluation-readiness-test frontend-lint frontend-test frontend-build scenario-scripts-lint github-config-lint

dependency-audit:
	go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...
	$(PNPM) --dir frontend audit --audit-level=low
	$(PNPM) --dir scripts/real-mcp audit --audit-level=low

fmt:
	gofmt -w $(GO_FILES)

gofmt-check:
	@files="$$(gofmt -l $(GO_FILES))"; \
	if [[ -n "$$files" ]]; then \
		echo "Go files need gofmt:"; \
		echo "$$files"; \
		exit 1; \
	fi

test:
	go test ./...

test-fresh:
	go test -count=1 ./...

test-race:
	go test -race ./...

test-fuzz:
	go test ./internal/domain -run '^$$' -fuzz '^FuzzEffectiveDataScopes$$' -fuzztime=$(FUZZ_TIME)
	go test ./internal/security -run '^$$' -fuzz '^FuzzValidateOutboundEndpoint$$' -fuzztime=$(FUZZ_TIME)
	go test ./internal/httpapi -run '^$$' -fuzz '^FuzzDecodeJSON$$' -fuzztime=$(FUZZ_TIME)
	go test ./internal/httpapi -run '^$$' -fuzz '^FuzzDecodeManagementMCPArguments$$' -fuzztime=$(FUZZ_TIME)

vet:
	go vet ./...

build:
	go build ./...

frontend-deps:
	$(PNPM) --dir frontend install --frozen-lockfile

frontend-lint: frontend-deps
	$(PNPM) --dir frontend lint

frontend-test: frontend-deps
	$(PNPM) --dir frontend test

frontend-build: frontend-deps
	$(PNPM) --dir frontend build

real-mcp-deps:
	$(PNPM) --dir scripts/real-mcp install --frozen-lockfile

makefile-targets-test:
	bash tests/makefile_targets_test.sh

evaluation-readiness-test:
	bash tests/evaluation_readiness_test.sh

scenario-scripts-lint:
	bash -n $(SCENARIO_SCRIPTS) $(SCENARIO_SCRIPT_LIBS) scripts/scenario-all.sh

github-config-lint:
	ruby -e 'require "yaml"; Dir[".github/**/*.yml"].sort.each { |file| YAML.load_file(file); puts "#{file} ok" }'

test-postgres:
	@if [[ -z "$$AGENT_HARBOR_TEST_DATABASE_URL" ]]; then \
		echo "AGENT_HARBOR_TEST_DATABASE_URL is required for make test-postgres" >&2; \
		exit 2; \
	fi
	go test ./internal/store -count=1

test-postgres-race:
	@if [[ -z "$$AGENT_HARBOR_TEST_DATABASE_URL" ]]; then \
		echo "AGENT_HARBOR_TEST_DATABASE_URL is required for make test-postgres-race" >&2; \
		exit 2; \
	fi
	go test -race ./internal/store -count=1

test-postgres-notice:
	@if [[ -z "$$AGENT_HARBOR_TEST_DATABASE_URL" ]]; then \
		echo "AGENT_HARBOR_TEST_DATABASE_URL not set: PostgreSQL integration tests are skipped by go test (CI runs them in the postgres job; set the variable to run them locally, noting the suite drops and recreates the public schema first)"; \
	else \
		echo "AGENT_HARBOR_TEST_DATABASE_URL set: PostgreSQL integration tests run in the go test steps (schema is dropped and recreated first)"; \
	fi

run:
	go run ./cmd/agent-harbor

mock-mcp:
	scripts/mock-mcp-server.py --host "$${MOCK_MCP_HOST:-127.0.0.1}" --port "$${MOCK_MCP_PORT:-8787}"

real-mcp: real-mcp-deps
	$(PNPM) --dir scripts/real-mcp start

demo: scripts/demo.sh
	scripts/demo.sh

# Both isolated journeys use only the local toolchain and module cache.
define offline_approval_env
	@set -eu; \
	export GOENV=off GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOVCS='*:off' GOTELEMETRY=off; \
	version="$$(awk '$$1 == "go" {print $$2}' go.mod)"; \
	cache="$$(go env GOMODCACHE)"; \
	pinned="$$cache/golang.org/toolchain@v0.0.1-go$$version.$$(go env GOHOSTOS)-$$(go env GOHOSTARCH)/bin/go"; \
	if [[ ! -x "$$pinned" ]]; then pinned=go; fi; \
	env -i PATH="$$PATH" HOME="$$HOME" GOMODCACHE="$$cache" GOENV=off GOWORK=off \
		GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOVCS='*:off' GOTELEMETRY=off
endef

.PHONY: approval-loop approval-browser
approval-loop:
	$(offline_approval_env) AGENT_HARBOR_TEST_REAL_MCP=1 "$$pinned" test -mod=readonly -count=1 -v -run '^TestPermissionPackageApprovalLoop$$' ./internal/httpapi

approval-browser:
	$(offline_approval_env) GO_BINARY="$$pinned" NODE_PATH="$${NODE_PATH:-}" PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1 \
		WEBKIT_EXECUTABLE_PATH="$${WEBKIT_EXECUTABLE_PATH:-}" node frontend/scripts/approval-browser.mjs

evaluation-readiness: scripts/evaluation-readiness.sh
	scripts/evaluation-readiness.sh

core-journey:
	bash scripts/scenario-core-journey.sh

scenario-permission-package-approval:
	@if [[ -n "$${BASE_URL:-}" ]]; then \
		bash scripts/scenario-permission-package-approval.sh; \
	else \
		source scripts/lib/ports.sh; \
		run_id="permission-package-approval-$$(date +%Y%m%d%H%M%S)"; \
		api_host="$${AGENT_HARBOR_PERMISSION_PACKAGE_API_HOST:-127.0.0.1}"; \
		api_port="$${AGENT_HARBOR_PERMISSION_PACKAGE_API_PORT:-9197}"; \
		api_addr="$${AGENT_HARBOR_PERMISSION_PACKAGE_API_ADDR:-$${api_host}:$${api_port}}"; \
		base_url="http://$${api_host}:$${api_port}"; \
		mcp_port="$${MOCK_MCP_PORT:-8797}"; \
		log_dir="$${TMPDIR:-/tmp}/agent-harbor-permission-package-approval-$${run_id}"; \
		requester_key="permission-package-requester-key-$${run_id}"; \
		reviewer_key="permission-package-reviewer-key-$${run_id}"; \
		assert_port_free "API" "$$api_port"; \
		assert_port_free "MCP" "$$mcp_port"; \
		mkdir -p "$$log_dir"; \
		cleanup() { \
			if [[ -n "$${api_pid:-}" ]]; then \
				kill "$$api_pid" >/dev/null 2>&1 || true; \
				wait "$$api_pid" >/dev/null 2>&1 || true; \
			fi; \
		}; \
		trap cleanup EXIT; \
		go build -o "$$log_dir/api-server" ./cmd/agent-harbor || exit 1; \
		AGENT_HARBOR_ADDR="$$api_addr" \
		AGENT_HARBOR_ADMIN_IDENTITIES="requester=$$requester_key;security-reviewer=$$reviewer_key" \
		AGENT_HARBOR_ALLOW_PRIVATE_UPSTREAMS=true \
			"$$log_dir/api-server" >"$$log_dir/api.log" 2>&1 & \
		api_pid="$$!"; \
		for _ in $$(seq 1 80); do \
			if curl -fsS "$$base_url/healthz" >/dev/null 2>&1; then \
				break; \
			fi; \
			sleep 0.25; \
		done; \
		if ! curl -fsS "$$base_url/healthz" >/dev/null 2>&1; then \
			echo "AgentHarbor API did not become ready for scenario-permission-package-approval" >&2; \
			tail -80 "$$log_dir/api.log" >&2 || true; \
			exit 1; \
		fi; \
		BASE_URL="$$base_url" \
		REQUESTER_ADMIN_KEY="$$requester_key" \
		REVIEWER_ADMIN_KEY="$$reviewer_key" \
		ADMIN_KEY="$$requester_key" \
		RUN_ID="$$run_id" \
		MOCK_MCP_PORT="$$mcp_port" \
			bash scripts/scenario-permission-package-approval.sh; \
	fi

ai-admin-browser-journey: frontend-deps
	bash scripts/scenario-ai-admin-browser-journey.sh

web-console-production-journey: frontend-deps real-mcp-deps
	bash scripts/scenario-web-console-production-journey.sh

production-hardening:
	bash scripts/scenario-production-hardening.sh

scenario-harbor-policy:
	AGENT_HARBOR_TEST_DATABASE_URL="$${AGENT_HARBOR_TEST_DATABASE_URL:-}" bash scripts/scenario-harbor-policy.sh

scenario-admin-tenant-boundary:
	bash scripts/scenario-admin-tenant-boundary.sh

scenario-admin-access-management:
	bash scripts/scenario-admin-access-management.sh

.PHONY: scenario-tenant-permission-center scenario-stdio-audit

scenario-stdio-audit:
	python3 scripts/stdio-audit-quickstart.py
scenario-tenant-permission-center: build
	bash scripts/scenario-tenant-permission-center.sh

scenario-all:
	bash scripts/scenario-all.sh
