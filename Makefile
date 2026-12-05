# MeshInspect development shortcuts.
# This machine may have limited RAM: targets run one heavy job at a time.

.PHONY: up up-full down rebuild logs api-dev web-dev engine-test api-test web-check web-test e2e check test lint clean

up: ## start postgres (the default compose profile)
	docker compose up -d

up-full: ## start postgres + api + engine containers (builds images)
	docker compose --profile full up --build -d

down: ## stop all containers, keeping volumes
	docker compose --profile full down

rebuild: ## rebuild images from scratch
	docker compose --profile full build --no-cache

logs: ## tail stack logs
	docker compose --profile full logs -f

api-dev: ## run the api server on the host (needs postgres from make up)
	cd apps/api && MI_DATABASE_URL="postgres://meshinspect:meshinspect@localhost:54330/meshinspect?sslmode=disable" go run ./cmd/server

web-dev: ## run the web dev server on the host (proxies /api to :8080)
	pnpm --filter @meshinspect/web dev

engine-test: ## run the python analysis engine tests
	cd workers/mesh-engine && .venv/bin/python -m pytest

api-test: ## run the go api tests
	cd apps/api && go test -p 2 ./...

web-check: ## lint, format-check and typecheck the web app
	pnpm check

web-test: ## run the frontend unit tests
	pnpm test

e2e: ## run the browser smoke test (needs make up + api-dev + worker + web-dev)
	pnpm --filter @meshinspect/web e2e

check: api-test engine-test web-check ## run every check locally

test: api-test engine-test web-test ## run every test suite

lint: ## format everything
	pnpm fix
	cd apps/api && gofmt -w .

clean: ## remove build output and caches (not the database volume)
	docker compose --profile full down -v --remove-orphans
	rm -rf node_modules apps/web/dist packages/*/dist apps/api/bin
	find . -name __pycache__ -type d -prune -exec rm -rf {} +