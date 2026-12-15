COMPOSE ?= docker compose -f infra/compose.yaml
PYTHON ?= python3.12
HTTP_PORT ?= 8080
BASE_URL ?= http://localhost:$(HTTP_PORT)

.PHONY: help up down reset build logs ps migrate seed import smoke setup \
	test test-api test-integration test-web test-calc test-generator test-e2e typecheck lint

help:
	@echo "make up | down | ps | logs | smoke | setup | test | test-integration | test-e2e | lint (см. README.md)"

up: build
	$(COMPOSE) up --wait --wait-timeout 120 nginx
	$(COMPOSE) run --rm -T importer

down:
	$(COMPOSE) --profile demo down --remove-orphans

reset:
	$(COMPOSE) --profile demo down --remove-orphans -v

build:
	$(COMPOSE) --profile demo build

logs:
	$(COMPOSE) logs -f --tail=100

ps:
	$(COMPOSE) ps

migrate:
	$(COMPOSE) up --wait db
	$(COMPOSE) run --build --no-deps --rm -T --entrypoint /app/migrate api up

seed:
	$(COMPOSE) run --build --rm -T seed

import:
	$(COMPOSE) run --rm -T importer

smoke:
	curl -fsS "$(BASE_URL)/healthz"
	curl -fsS "$(BASE_URL)/readyz"

setup:
	cd tools/synthetic_generator && $(PYTHON) -m venv .venv && .venv/bin/pip install -e '.[dev]'
	cd apps/web && npm ci

test: test-api test-calc test-web test-generator

test-e2e:
	cd apps/web && PLAYWRIGHT_BASE_URL="$${PLAYWRIGHT_BASE_URL:-$(BASE_URL)}" npm run e2e

test-api:
	cd services/api && go test ./...

test-integration:
	@set -e; \
	container=$$(docker run -d --rm -e POSTGRES_PASSWORD=survey_test -e POSTGRES_DB=survey_test -p 127.0.0.1::5432 postgres:16-alpine); \
	trap 'docker rm -f $$container >/dev/null 2>&1 || true' EXIT; \
	for i in $$(seq 1 60); do docker exec $$container pg_isready -U postgres -d survey_test >/dev/null 2>&1 && break; sleep 1; done; \
	port=$$(docker port $$container 5432/tcp | head -1 | sed 's/.*://'); \
	cd services/api && TEST_DATABASE_URL="postgres://postgres:survey_test@127.0.0.1:$$port/survey_test" go test -race ./...

test-calc:
	cd packages/calccore && go test ./...

test-web:
	cd apps/web && npm test

test-generator:
	cd tools/synthetic_generator && .venv/bin/python -m pytest

typecheck:
	cd apps/web && npm run typecheck

lint: typecheck
	cd apps/web && npm run gen:api -- --check
	cd services/api && go vet ./...
	cd packages/calccore && go vet ./...
	cd tools/synthetic_generator && .venv/bin/ruff check .
