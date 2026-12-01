.PHONY: fmt lint check-generated generate generate-sql migrate

export DATABASE_URL ?= postgres://users:users@localhost:5434/users?sslmode=disable
export PSQL_DSN ?= $(DATABASE_URL)

lint:
	go tool golangci-lint config verify
	go tool golangci-lint run
	go run github.com/fe3dback/go-arch-lint@v1.19.0 check

check-generated:
	go tool golangci-lint run --enable-only gocritic

fmt:
	go tool golangci-lint fmt

.PHONY: fix
fix:
	go tool golangci-lint config verify
	go tool golangci-lint run --fix ./...

generate: generate-sql generate-api

generate-sql:
	@test -n "$$PSQL_DSN" || (echo 'PSQL_DSN must point to a migrated PostgreSQL database'; exit 1)
	@mkdir -p internal/generated/bob/user
	@cp internal/repository/user/queries.sql internal/generated/bob/user/queries.sql
	@trap 'rm -f internal/generated/bob/user/queries.sql' EXIT; go tool bobgen-psql -c bobgen.yaml
	$(MAKE) check-generated

migrate:
	go run ./cmd/migrate

.PHONY: generate-api
generate-api:
	go tool oapi-codegen -config api/server/auth/oapi-codegen.yaml api/server/auth/openapi.yaml

.PHONY: docs docs-build docs-install
ifeq ($(OS),Windows_NT)
docs-install:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/docs.ps1 -Action install

docs:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/docs.ps1 -Action serve

docs-build:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/docs.ps1 -Action build
else
PYTHON ?= python3
docs-install:
	$(PYTHON) -m venv .venv-docs
	.venv-docs/bin/python -m pip install -r requirements-docs.txt

docs: docs-install
	.venv-docs/bin/python -m mkdocs serve

docs-build: docs-install
	.venv-docs/bin/python -m mkdocs build --strict
endif
