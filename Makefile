.PHONY: help web-dev web-build go-vet go-test go-build go-tidy ci up down logs clean

GO_MODULES := packages/events services/api services/bot services/image

help: ## Lista los objetivos disponibles
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | sed -E 's/:[^#]*## /\t/'

web-dev: ## Levanta el frontend (Vite, puerto 5173)
	npm run dev

web-build: ## Typecheck + build del frontend
	npm run build

go-vet: ## go vet en todos los módulos Go
	@for m in $(GO_MODULES); do echo "==> $$m"; (cd $$m && go vet ./...) || exit 1; done

go-test: ## go test en todos los módulos Go
	@for m in $(GO_MODULES); do echo "==> $$m"; (cd $$m && go test ./...) || exit 1; done

go-build: ## go build en todos los módulos Go
	@for m in $(GO_MODULES); do echo "==> $$m"; (cd $$m && go build ./...) || exit 1; done

go-tidy: ## go mod tidy en todos los módulos Go
	@for m in $(GO_MODULES); do echo "==> $$m"; (cd $$m && go mod tidy) || exit 1; done

ci: web-build go-vet go-test go-build ## Todo lo que valida GitHub Actions

up: ## Levanta Postgres y los tres servicios
	docker compose up --build -d

down: ## Detiene los servicios (conserva los datos)
	docker compose down

logs: ## Sigue los logs de los servicios
	docker compose logs -f api bot image

clean: ## Detiene los servicios y borra el volumen de Postgres
	docker compose down -v
