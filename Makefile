# MeshInspect development shortcuts.
# This machine may have limited RAM: targets run one heavy job at a time.

.PHONY: up down rebuild logs migrate engine-test api-test web-check web-test check test lint clean

up: ## start the full stack (postgres, api, engine, web)
	docker compose up --build

down: ## stop the stack, keeping volumes
	docker compose down

rebuild: ## rebuild images from scratch
	docker compose build --no-cache

logs: ## tail stack logs
	docker compose logs -f

migrate: ## apply database migrations (run inside the api container)
	docker compose exec api goose -dir /migrations up

engine-test: ## run the python analysis engine tests
	cd workers/mesh-engine && .venv/bin/python -m pytest

api-test: ## run the go api tests
	cd apps/api && go test -p 2 ./...

web-check: ## lint, format-check and typecheck the web app
	pnpm check

web-test: ## run the frontend unit tests
	pnpm test

check: api-test engine-test web-check ## run every check locally

test: api-test engine-test web-test ## run every test suite

lint: ## format everything
	pnpm fix
	cd apps/api && gofmt -w .

clean: ## remove build output and caches (not the database volume)
	docker compose down -v --remove-orphans
	rm -rf node_modules apps/web/dist packages/*/dist
	find . -name __pycache__ -type d -prune -exec rm -rf {} +