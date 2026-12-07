.PHONY: fmt lint check-generated generate generate-sql migrate

DATABASE_URL ?= postgres://users:users@localhost:5434/users?sslmode=disable
ifeq ($(wildcard .env .env.override),)
export DATABASE_URL
endif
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
	@mkdir -p internal/generated/bob
	@cp internal/repository/user/queries.sql internal/generated/bob/queries.sql
	@trap 'rm -f internal/generated/bob/queries.sql' EXIT; go tool bobgen-psql -c bobgen.yaml
	$(MAKE) check-generated

migrate:
	go run ./cmd/migrate

.PHONY: generate-api
generate-api:
	@mkdir -p internal/generated/api/public
	go tool oapi-codegen -config api/server/auth/oapi-codegen.yaml api/server/auth/openapi.yaml
	go tool oapi-codegen -config api/server/auth/oapi-codegen-public.yaml api/server/auth/openapi.yaml

.PHONY: docs docs-build docs-install
PYTHON ?= python

docs-install:
	$(PYTHON) -m pip install -r requirements-docs.txt

docs:
	$(PYTHON) -m mkdocs serve

docs-build:
	$(PYTHON) -m mkdocs build --strict

.PHONY: test-e2e
test-e2e:
	go test -tags=e2e -count=1 ./tests/e2e
